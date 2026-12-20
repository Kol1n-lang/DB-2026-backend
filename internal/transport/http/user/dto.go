package user

import (
	"time"

	"MyStartApp/internal/domain"
	"github.com/google/uuid"
)

type RegisterReq struct {
	Nickname string `json:"nickname" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginReq struct {
	Nickname string `json:"nickname" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AuthResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type UserMeResp struct {
	ID        uuid.UUID   `json:"id"`
	Nickname  string      `json:"nickname"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Artist    *ArtistInfo `json:"artist,omitempty"`
}

type ArtistInfo struct {
	ID          uuid.UUID      `json:"id"`
	AvatarURL   *string        `json:"avatar_url"`
	AudioURL    *string        `json:"audio_url,omitempty"`
	Description *string        `json:"description,omitempty"`
	Genres      []domain.Genre `json:"genres,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
