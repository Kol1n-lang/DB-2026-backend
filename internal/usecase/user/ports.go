package user

import (
	"context"

	"MyStartApp/internal/domain"
	"github.com/google/uuid"
)

type UserRepository interface {
	CheckUserAlreadyExists(ctx context.Context, nickname string) (bool, error)
	CreateUser(ctx context.Context, user *domain.User) error
	GetPasswordHashByNickname(ctx context.Context, nickname string) (string, *domain.User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*domain.UserWithProfile, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type RegisterInput struct {
	Nickname string `json:"nickname" validate:"required,min=3"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginInput struct {
	Nickname string `json:"nickname" validate:"required"`
	Password string `json:"password" validate:"required"`
}
