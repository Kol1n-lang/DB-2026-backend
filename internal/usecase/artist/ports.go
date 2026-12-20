package artist

import (
	"context"

	"MyStartApp/internal/domain"

	"github.com/google/uuid"
)

type ArtistUseCase interface {
	CreateArtist(ctx context.Context, input CreateArtistInput) (*ArtistOutput, error)
	UpdateArtist(ctx context.Context, input UpdateArtistInput) (*ArtistOutput, error)
	GetArtistByID(ctx context.Context, artistID uuid.UUID) (*ArtistOutput, error)
	DeleteArtist(ctx context.Context, userID uuid.UUID) error

	GetDiscoveryArtists(ctx context.Context, viewerUserID uuid.UUID, limit int) (*DiscoveryOutput, error)
	ArtistAction(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID, action string) error
	RemoveArtistLike(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID) error

	GetLikedArtists(ctx context.Context, viewerUserID uuid.UUID) ([]ArtistOutput, error)
	GetWhoLikedMe(ctx context.Context, viewerUserID uuid.UUID) ([]ArtistOutput, error)

	GetAllGenres(ctx context.Context) ([]domain.Genre, error)
}

type CreateArtistInput struct {
	UserID      uuid.UUID
	Avatar      []byte
	AvatarExt   string
	Audio       []byte
	AudioExt    string
	Description string
	GenreIDs    []uuid.UUID
}

type UpdateArtistInput struct {
	UserID      uuid.UUID
	Avatar      []byte
	AvatarExt   string
	Audio       []byte
	AudioExt    string
	Description *string
	GenreIDs    []uuid.UUID
}

type ArtistOutput struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Nickname    string
	AvatarURL   string
	AudioURL    string
	Description string
	Genres      []domain.Genre
	CreatedAt   string
	UpdatedAt   string
}

type DiscoveryOutput struct {
	Artists []ArtistOutput `json:"artists"`
	HasMore bool           `json:"has_more"`
}

type UserOutput struct {
	ID        uuid.UUID `json:"id"`
	Nickname  string    `json:"nickname"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type UserWithArtistOutput struct {
	ID        uuid.UUID `json:"id"`
	Nickname  string    `json:"nickname"`
	AvatarURL string    `json:"avatar_url"`
	AudioURL  string    `json:"audio_url,omitempty"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}
