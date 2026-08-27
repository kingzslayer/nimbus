package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/config"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
	"nimbus.ai/services/finance/internal/model/enum"
	prepository "nimbus.ai/services/finance/internal/repository/postgres"
	"nimbus.ai/services/finance/internal/utils"
)

var runProgressFields = []string{
	"messages_seen", "messages_stored", "messages_failed", "transactions_created", "unmatched",
}

type SyncService interface {
	Start(ctx context.Context, userID uuid.UUID, kind enum.SyncKind, from, to *time.Time) (*db.SyncRun, error)
	Replay(ctx context.Context, userID uuid.UUID) (int, error)
	History(ctx context.Context, userID uuid.UUID, limit int) ([]db.SyncRun, error)
	Status(ctx context.Context, userID, runID uuid.UUID) (*db.SyncRun, error)
}

type SyncWorker interface {
	ProcessQueued(ctx context.Context, limit int) error
	EnqueueAll(ctx context.Context) error
}

type syncService struct {
	cfg      *config.SyncConfig
	gmail    GmailService
	ingest   IngestService
	account  AccountService
	accounts prepository.MailAccountRepository
	senders  prepository.MailSenderRepository
	runs     prepository.SyncRunRepository
}

func NewSyncService(
	cfg *config.SyncConfig,
	gmail GmailService,
	ingest IngestService,
	account AccountService,
	accounts prepository.MailAccountRepository,
	senders prepository.MailSenderRepository,
	runs prepository.SyncRunRepository,
) (SyncService, SyncWorker) {
	s := &syncService{
		cfg: cfg, gmail: gmail, ingest: ingest, account: account,
		accounts: accounts, senders: senders, runs: runs,
	}
	return s, s
}

func (s *syncService) Start(
	ctx context.Context,
	userID uuid.UUID,
	kind enum.SyncKind,
	from, to *time.Time,
) (*db.SyncRun, error) {
	account, err := s.account.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	pending, err := s.runs.Pending(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	if pending != nil {
		logger.Warn(ctx, "sync already queued or running",
			zap.String("account_id", account.ID.String()),
			zap.String("run_id", pending.ID.String()),
		)
		return nil, errs.SyncAlreadyRunning
	}

	if kind == enum.SyncBackfill && from == nil {
		start := time.Now().UTC().AddDate(0, 0, -s.cfg.BackfillDays())
		from = &start
	}

	run := &db.SyncRun{
		UserID:    userID,
		AccountID: account.ID,
		Kind:      kind,
		Status:    enum.SyncQueued,
		QueuedAt:  time.Now().UTC(),
		RangeFrom: from,
		RangeTo:   to,
	}
	if err := s.runs.Create(ctx, run); err != nil {
		return nil, err
	}

	logger.Info(ctx, "sync queued",
		zap.String("run_id", run.ID.String()),
		zap.String("kind", string(kind)),
	)
	return run, nil
}

func (s *syncService) Replay(ctx context.Context, userID uuid.UUID) (int, error) {
	account, err := s.account.Get(ctx, userID)
	if err != nil {
		return 0, err
	}

	senders, err := s.senders.ListEnabled(ctx, account.ID)
	if err != nil {
		return 0, err
	}
	return s.ingest.Replay(ctx, userID, senders)
}

func (s *syncService) History(ctx context.Context, userID uuid.UUID, limit int) ([]db.SyncRun, error) {
	return s.runs.ListByUser(ctx, userID, limit)
}

func (s *syncService) Status(ctx context.Context, userID, runID uuid.UUID) (*db.SyncRun, error) {
	return s.runs.GetByID(ctx, userID, runID)
}

func (s *syncService) ProcessQueued(ctx context.Context, limit int) error {
	runs, err := s.runs.Claim(ctx, limit, s.cfg.StaleAfter())
	if err != nil {
		return err
	}

	for i := range runs {
		run := runs[i]
		account, err := s.accounts.GetByID(ctx, run.AccountID)
		if err != nil {
			if failErr := s.fail(ctx, &run, err); failErr != nil {
				logger.Error(ctx, "marking run failed did not stick",
					zap.String("run_id", run.ID.String()),
					zap.Error(failErr),
				)
			}
			continue
		}

		if err := s.execute(ctx, &run, account); err != nil {
			logger.Error(ctx, "claimed sync run failed",
				zap.String("run_id", run.ID.String()),
				zap.Error(err),
			)
		}
	}
	return nil
}

func (s *syncService) EnqueueAll(ctx context.Context) error {
	accounts, err := s.accounts.ListConnected(ctx)
	if err != nil {
		return err
	}

	for i := range accounts {
		account := accounts[i]

		pending, err := s.runs.Pending(ctx, account.ID)
		if err != nil {
			logger.Error(ctx, "could not check for a pending run, skipping account",
				zap.String("account_id", account.ID.String()),
				zap.Error(err),
			)
			continue
		}
		if pending != nil {
			logger.Warn(ctx, "skipping enqueue, a run is already pending",
				zap.String("account_id", account.ID.String()),
				zap.String("run_id", pending.ID.String()),
			)
			continue
		}

		run := &db.SyncRun{
			UserID:    account.UserID,
			AccountID: account.ID,
			Kind:      enum.SyncIncremental,
			Status:    enum.SyncQueued,
			QueuedAt:  time.Now().UTC(),
		}
		if err := s.runs.Create(ctx, run); err != nil {
			logger.Error(ctx, "scheduled sync could not be queued",
				zap.String("account_id", account.ID.String()),
				zap.Error(err),
			)
		}
	}
	return nil
}

func (s *syncService) execute(ctx context.Context, run *db.SyncRun, account *db.MailAccount) error {
	account, err := s.account.Refresh(ctx, account)
	if err != nil {
		return s.fail(ctx, run, err)
	}

	senders, err := s.senders.ListEnabled(ctx, account.ID)
	if err != nil {
		return s.fail(ctx, run, err)
	}
	if len(senders) == 0 {
		logger.Warn(ctx, "sync has no sender rules to search",
			zap.String("account_id", account.ID.String()),
		)
		return s.finish(ctx, run)
	}

	token := utils.Token(account)

	if run.Kind == enum.SyncIncremental && account.HistoryID > 0 {
		page, historyErr := s.gmail.History(ctx, token, account.HistoryID)
		if historyErr == nil {
			counts, err := s.ingest.Page(ctx, account, senders, page.MessageIDs)
			s.tally(run, counts)
			if err != nil {
				return s.fail(ctx, run, err)
			}
			if page.HistoryID > 0 {
				account.HistoryID = page.HistoryID
			}
			return s.complete(ctx, run, account)
		}
		logger.Warn(ctx, "gmail history unusable, falling back to a windowed search",
			zap.Uint64("start_history_id", account.HistoryID),
			zap.Error(historyErr),
		)
		lookback := time.Now().UTC().AddDate(0, 0, -s.cfg.LookbackDays())
		run.RangeFrom = &lookback
	}

	search := utils.GmailSearch(ctx, senders, run.RangeFrom, run.RangeTo)
	if search == "" {
		return s.finish(ctx, run)
	}

	pageToken := run.Cursor
	for page := 0; page < s.cfg.MaxPages(); page++ {
		listed, err := s.gmail.ListIDs(ctx, token, search, pageToken, s.cfg.PageSize())
		if err != nil {
			return s.fail(ctx, run, err)
		}

		counts, err := s.ingest.Page(ctx, account, senders, listed.MessageIDs)
		s.tally(run, counts)
		if err != nil {
			return s.fail(ctx, run, err)
		}

		pageToken = listed.NextPageToken
		run.Cursor = pageToken
		if err := s.runs.Update(ctx, run, append([]string{"cursor"}, runProgressFields...)...); err != nil {
			return s.fail(ctx, run, err)
		}
		if pageToken == "" {
			break
		}
	}

	if pageToken != "" {
		return s.continuation(ctx, run)
	}

	if profile, err := s.gmail.Profile(ctx, token); err == nil {
		account.HistoryID = profile.HistoryID
	} else {
		logger.Warn(ctx, "could not read gmail profile for a new history id", zap.Error(err))
	}

	return s.complete(ctx, run, account)
}

func (s *syncService) continuation(ctx context.Context, run *db.SyncRun) error {
	next := &db.SyncRun{
		UserID:    run.UserID,
		AccountID: run.AccountID,
		Kind:      run.Kind,
		Status:    enum.SyncQueued,
		QueuedAt:  time.Now().UTC(),
		RangeFrom: run.RangeFrom,
		RangeTo:   run.RangeTo,
		Cursor:    run.Cursor,
	}

	logger.Info(ctx, "sync hit the page ceiling, queueing a continuation run",
		zap.String("run_id", run.ID.String()),
		zap.Int("max_pages", s.cfg.MaxPages()),
	)

	if err := s.finish(ctx, run); err != nil {
		return err
	}
	return s.runs.Create(ctx, next)
}

func (s *syncService) tally(run *db.SyncRun, counts Counts) {
	run.MessagesSeen += counts.Seen
	run.MessagesStored += counts.Stored
	run.MessagesFailed += counts.Failed
	run.TransactionsCreated += counts.Transactions
	run.Unmatched += counts.Unmatched
}

func (s *syncService) complete(ctx context.Context, run *db.SyncRun, account *db.MailAccount) error {
	syncedAt := time.Now().UTC()
	account.LastSyncedAt = &syncedAt
	if err := s.accounts.Update(ctx, account, "history_id", "last_synced_at"); err != nil {
		return s.fail(ctx, run, err)
	}
	return s.finish(ctx, run)
}

func (s *syncService) finish(ctx context.Context, run *db.SyncRun) error {
	finishedAt := time.Now().UTC()
	run.Status = enum.SyncCompleted
	run.FinishedAt = &finishedAt
	run.Cursor = ""

	logger.Info(ctx, "sync run finished",
		zap.String("run_id", run.ID.String()),
		zap.Int("seen", run.MessagesSeen),
		zap.Int("stored", run.MessagesStored),
		zap.Int("failed", run.MessagesFailed),
		zap.Int("transactions", run.TransactionsCreated),
		zap.Int("unmatched", run.Unmatched),
	)
	return s.runs.Update(ctx, run,
		append([]string{"status", "finished_at", "cursor"}, runProgressFields...)...)
}

func (s *syncService) fail(ctx context.Context, run *db.SyncRun, cause error) error {
	finishedAt := time.Now().UTC()
	run.Status = enum.SyncFailed
	run.FinishedAt = &finishedAt
	run.Error = cause.Error()

	logger.Error(ctx, "sync failed",
		zap.String("run_id", run.ID.String()),
		zap.Error(cause),
	)
	if err := s.runs.Update(ctx, run,
		append([]string{"status", "finished_at", "error"}, runProgressFields...)...); err != nil {
		return err
	}
	return cause
}
