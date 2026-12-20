package user

import (
	"context"
	"errors"
	"time"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/infrastructure/config"
	myJWT "MyStartApp/internal/infrastructure/jwt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserAlreadyExists  = errors.New("user with this nickname already exists")
	ErrInvalidCredentials = errors.New("invalid nickname or password")
)

type UserService struct {
	repo   UserRepository
	cfg    *config.JWTConfig
	jwtSvc *myJWT.JWTService
}

func NewUserService(repo UserRepository, cfg *config.JWTConfig) *UserService {
	return &UserService{
		repo:   repo,
		cfg:    cfg,
		jwtSvc: myJWT.NewJWTService(cfg.SecretKey),
	}
}

func (s *UserService) Register(ctx context.Context, input RegisterInput) error {
	exists, err := s.repo.CheckUserAlreadyExists(ctx, input.Nickname)
	if err != nil {
		return err
	}
	if exists {
		return ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	now := time.Now()
	newUser := &domain.User{
		ID:           uuid.New(),
		Nickname:     input.Nickname,
		PasswordHash: string(hashedPassword),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	return s.repo.CreateUser(ctx, newUser)
}

func (s *UserService) Login(ctx context.Context, input LoginInput) (string, string, error) {
	passwordHash, dbUser, err := s.repo.GetPasswordHashByNickname(ctx, input.Nickname)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password))
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err := s.jwtSvc.GenerateAccessToken(dbUser.ID, dbUser.Nickname, s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshToken(dbUser.ID, s.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *UserService) RefreshTokens(ctx context.Context, refreshToken string) (string, string, error) {
	claims, err := s.jwtSvc.DecodeRefreshToken(refreshToken)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}

	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return "", "", errors.New("user not found")
	}

	accessToken, err := s.jwtSvc.GenerateAccessToken(user.ID, user.Nickname, s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, err = s.jwtSvc.GenerateRefreshToken(user.ID, s.cfg.RefreshTTL)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *UserService) GetMe(ctx context.Context, userID uuid.UUID) (*domain.UserWithProfile, error) {
	if userID == uuid.Nil {
		return nil, errors.New("invalid user id")
	}
	return s.repo.GetUserByID(ctx, userID)
}

func (s *UserService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return errors.New("invalid user id")
	}
	return s.repo.DeleteUser(ctx, userID)
}
