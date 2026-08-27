package service

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"nimbus.ai/pkg/client/resend"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/auth/internal/config"
	"nimbus.ai/services/auth/internal/errs"
	"nimbus.ai/services/auth/internal/model/db"
	"nimbus.ai/services/auth/internal/model/dto"
	"nimbus.ai/services/auth/internal/model/enum"
	"nimbus.ai/services/auth/internal/notifications"
	prepository "nimbus.ai/services/auth/internal/repository/postgres"
	rrepository "nimbus.ai/services/auth/internal/repository/redis"
	"nimbus.ai/services/auth/internal/utils"
)

type OTPService interface {
	Request(ctx context.Context, email string) error
	Verify(ctx context.Context, email, code string) (token string, err error)
}

type otpService struct {
	cfg      *config.OTPConfig
	mailer   *resend.Client
	renderer *notifications.Renderer
	otp      rrepository.OTPRepository
	user     prepository.UserRepository
	session  SessionService
}

func NewOTPService(
	cfg *config.OTPConfig,
	mailer *resend.Client,
	renderer *notifications.Renderer,
	otp rrepository.OTPRepository,
	user prepository.UserRepository,
	session SessionService,
) OTPService {
	return &otpService{
		cfg:      cfg,
		mailer:   mailer,
		renderer: renderer,
		otp:      otp,
		user:     user,
		session:  session,
	}
}

func (s *otpService) Request(ctx context.Context, email string) error {
	email = utils.Normalize(email)

	acquired, err := s.otp.StartCooldown(ctx, email)
	if err != nil {
		return httperr.From(err)
	}
	if !acquired {
		logger.Warn(ctx, "otp request: cooldown active", zap.String("email", email))
		return errs.OTPCooldown
	}

	code, err := utils.RandomCode(config.OTPCodeLength)
	if err != nil {
		logger.Error(ctx, "otp request: code generation failed", zap.Error(err))
		return httperr.From(err)
	}

	if err := s.otp.Save(ctx, email, utils.HashCode(code)); err != nil {
		return httperr.From(err)
	}

	body, err := s.renderer.OTP(dto.OtpEmailData{Code: code, ExpiryMinutes: s.cfg.TTLSeconds() / 60})
	if err != nil {
		logger.Error(ctx, "otp request: render failed", zap.Error(err))
		return errs.OTPSendFailed
	}

	if err := s.mailer.Send(ctx, email, notifications.OTPSubject(code), body); err != nil {
		logger.Error(ctx, "otp request: send failed", zap.String("email", email), zap.Error(err))
		return errs.OTPSendFailed
	}

	logger.Info(ctx, "otp sent", zap.String("email", email))
	return nil
}

func (s *otpService) Verify(ctx context.Context, email, code string) (string, error) {
	email = utils.Normalize(email)

	hash, err := s.otp.Get(ctx, email)
	if err != nil {
		return "", err
	}

	if !utils.CodeMatches(hash, code) {
		attempts, aErr := s.otp.Attempt(ctx, email)
		if aErr != nil {
			return "", httperr.From(aErr)
		}
		if attempts >= s.cfg.MaxAttempts() {
			s.otp.Clear(ctx, email)
			logger.Warn(ctx, "otp verify: attempts exhausted", zap.String("email", email))
			return "", errs.OTPTooManyAttempts
		}
		logger.Warn(ctx, "otp verify: code mismatch", zap.String("email", email), zap.Int("attempts", attempts))
		return "", errs.OTPInvalid
	}
	s.otp.Clear(ctx, email)

	user, err := s.user.GetByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, errs.UserNotFound) {
			logger.Error(ctx, "otp verify: user lookup failed", zap.String("email", email), zap.Error(err))
			return "", httperr.From(err)
		}
		user = &db.User{Email: email, Status: enum.UserActive}
		if cErr := s.user.Create(ctx, user); cErr != nil {
			logger.Error(ctx, "otp verify: user create failed", zap.String("email", email), zap.Error(cErr))
			return "", httperr.From(cErr)
		}
	}

	token, err := s.session.Issue(ctx, user.ID.String())
	if err != nil {
		logger.Error(ctx, "otp verify: session issue failed", zap.String("email", email), zap.Error(err))
		return "", httperr.From(err)
	}

	return token, nil
}
