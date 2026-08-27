package parser

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/enum"
)

type Message struct {
	GmailMessageID string
	Subject        string
	From           string
	Body           string
	InternalDate   time.Time
}

type Result struct {
	Direction    enum.Direction
	AmountMinor  int64
	Currency     string
	OccurredAt   time.Time
	Counterparty string
	CounterVPA   string
	AccountHint  string
	Method       enum.Method
	ReferenceNo  string
	NeedsReview  bool
}

type Parser interface {
	Key() string
	Parse(ctx context.Context, msg Message) (*Result, error)
}

type Registry struct {
	order []Parser
	byKey map[string]Parser
}

func NewRegistry(parsers ...Parser) *Registry {
	r := &Registry{
		order: parsers,
		byKey: make(map[string]Parser, len(parsers)),
	}
	for _, p := range parsers {
		r.byKey[p.Key()] = p
	}
	return r
}

func (r *Registry) Keys() []string {
	keys := make([]string, 0, len(r.order))
	for _, p := range r.order {
		keys = append(keys, p.Key())
	}
	return keys
}

func (r *Registry) Parse(ctx context.Context, key string, msg Message) (*Result, error) {
	candidates := make([]Parser, 0, len(r.order)+1)
	keyed, registered := r.byKey[key]
	if registered {
		candidates = append(candidates, keyed)
	} else if key != "" {
		logger.Warn(ctx, "parser key not registered, trying every rule",
			zap.String("parser_key", key),
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}
	for _, p := range r.order {
		if registered && p.Key() == key {
			continue
		}
		candidates = append(candidates, p)
	}

	var lastErr error
	for _, p := range candidates {
		result, err := p.Parse(ctx, msg)
		if err == nil {
			return result, nil
		}
		if !errors.Is(err, errs.ParserNoMatch) {
			lastErr = err
			logger.Warn(ctx, "parser failed, trying the next rule",
				zap.String("parser_key", p.Key()),
				zap.String("gmail_message_id", msg.GmailMessageID),
				zap.Error(err),
			)
		}
	}

	if lastErr != nil {
		logger.Error(ctx, "every parser failed on this message",
			zap.String("gmail_message_id", msg.GmailMessageID),
			zap.String("from", msg.From),
			zap.Error(lastErr),
		)
		return nil, lastErr
	}

	logger.Warn(ctx, "no parser matched message",
		zap.String("gmail_message_id", msg.GmailMessageID),
		zap.String("from", msg.From),
		zap.String("subject", msg.Subject),
	)
	return nil, errs.ParserNoMatch
}
