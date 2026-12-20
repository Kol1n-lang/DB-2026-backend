package news

import (
	"context"

	"MyStartApp/internal/domain"
	"github.com/google/uuid"
)

type NewsUseCase interface {
	CreateNews(ctx context.Context, input CreateNewsInput) (*NewsOutput, error)
	UpdateNews(ctx context.Context, input UpdateNewsInput) (*NewsOutput, error)
	DeleteNews(ctx context.Context, userID, newsID uuid.UUID) error
	GetPublishedNews(ctx context.Context, limit, offset int) (*NewsListOutput, error)
	GetMyNews(ctx context.Context, userID uuid.UUID, limit, offset int) (*NewsListOutput, error)
	GetNewsByID(ctx context.Context, newsID uuid.UUID) (*NewsOutput, error)
	GetArtistByUserID(ctx context.Context, userID uuid.UUID) (*domain.Artist, error)
	PublishNews(ctx context.Context, userID, newsID uuid.UUID) (*NewsOutput, error)
}

type CreateNewsInput struct {
	UserID   uuid.UUID
	ArtistID uuid.UUID
	Title    string
	Content  string
	Image    []byte
	ImageExt string
	Audio    []byte
	AudioExt string
}

type NewsOutput struct {
	ID        uuid.UUID `json:"id"`
	ArtistID  uuid.UUID `json:"artist_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	ImageURL  string    `json:"image_url,omitempty"`
	AudioURL  string    `json:"audio_url,omitempty"`
	Status    string    `json:"status"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type UpdateNewsInput struct {
	UserID   uuid.UUID
	NewsID   uuid.UUID
	Title    string
	Content  string
	Image    []byte
	ImageExt string
	Audio    []byte
	AudioExt string
}

type NewsListOutput struct {
	News    []NewsOutput `json:"news"`
	Total   int          `json:"total"`
	HasMore bool         `json:"has_more"`
}
