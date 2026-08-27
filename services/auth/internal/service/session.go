package service

import (
	"context"

	"go.uber.org/zap"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	repository "nimbus.ai/services/auth/internal/repository/redis"
)

type SessionService interface {
	Issue(ctx context.Context, userID string) (token string, err error)
	Logout(ctx context.Context, token string) error
}

type sessionService struct {
	session repository.SessionRepository
}

func NewSessionService(session repository.SessionRepository) SessionService {
	return &sessionService{session: session}
}

func (s *sessionService) Issue(ctx context.Context, userID string) (string, error) {
	token, err := s.session.Create(ctx, userID)
	if err != nil {
		logger.Error(ctx, "session issue failed", zap.String("user_id", userID), zap.Error(err))
		return "", httperr.From(err)
	}
	return token, nil
}

func (s *sessionService) Logout(ctx context.Context, token string) error {
	if err := s.session.Delete(ctx, token); err != nil {
		logger.Error(ctx, "session logout failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
