package service

import (
	"context"

	"go.uber.org/zap"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/auth/internal/model/db"
	"nimbus.ai/services/auth/internal/model/dto"
	repository "nimbus.ai/services/auth/internal/repository/postgres"
	"nimbus.ai/services/auth/internal/utils"
)

type ProfileService interface {
	Get(ctx context.Context, userID string) (*db.User, error)
	Update(ctx context.Context, userID string, in dto.UpdateProfileRequest) (*db.User, error)
}

type profileService struct {
	user repository.UserRepository
}

func NewProfileService(user repository.UserRepository) ProfileService {
	return &profileService{user: user}
}

func (s *profileService) Get(ctx context.Context, userID string) (*db.User, error) {
	user, err := s.user.GetByID(ctx, userID)
	if err != nil {
		logger.Error(ctx, "profile get failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}
	return user, nil
}

func (s *profileService) Update(ctx context.Context, userID string, in dto.UpdateProfileRequest) (*db.User, error) {
	user, err := s.user.GetByID(ctx, userID)
	if err != nil {
		logger.Error(ctx, "profile update: get user failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}

	before := user.AuditFields()
	if in.Name != "" {
		user.Name = in.Name
	}

	changes := utils.Diff(before, user.AuditFields())
	if len(changes) == 0 {
		logger.Info(ctx, "profile update: no changes", zap.String("user_id", userID))
		return user, nil
	}
	fields := make([]string, len(changes))
	for i, ch := range changes {
		fields[i] = ch.Field
	}
	if err := s.user.Update(ctx, user, fields...); err != nil {
		logger.Error(ctx, "profile update: save failed", zap.String("user_id", userID), zap.Error(err))
		return nil, httperr.From(err)
	}

	logger.Info(ctx, "profile updated", zap.String("user_id", userID), zap.Any("changes", changes))
	return user, nil
}
