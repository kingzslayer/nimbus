package repository

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"nimbus.ai/pkg/http/httperr"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/pkg/orm"
	"nimbus.ai/services/auth/internal/errs"
	"nimbus.ai/services/auth/internal/model/db"
)

type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*db.User, error)
	GetByID(ctx context.Context, id string) (*db.User, error)
	Create(ctx context.Context, user *db.User) error
	Update(ctx context.Context, user *db.User, fields ...string) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*db.User, error) {
	var user db.User
	err := orm.DB(ctx, r.db).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "user not found by email", zap.String("email", email))
		return nil, errs.UserNotFound
	}
	if err != nil {
		logger.Error(ctx, "get user by email failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*db.User, error) {
	var user db.User
	err := orm.DB(ctx, r.db).Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		logger.Warn(ctx, "user not found by id", zap.String("id", id))
		return nil, errs.UserNotFound
	}
	if err != nil {
		logger.Error(ctx, "get user by id failed", zap.Error(err))
		return nil, httperr.From(err)
	}
	return &user, nil
}

func (r *userRepository) Create(ctx context.Context, user *db.User) error {
	if err := orm.DB(ctx, r.db).Create(user).Error; err != nil {
		logger.Error(ctx, "create user failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, user *db.User, fields ...string) error {
	if len(fields) == 0 {
		return nil
	}
	if err := orm.DB(ctx, r.db).Model(user).Select(fields).Updates(user).Error; err != nil {
		logger.Error(ctx, "update user failed", zap.Error(err))
		return httperr.From(err)
	}
	return nil
}
