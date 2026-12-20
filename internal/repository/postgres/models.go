package postgres

import (
	"time"

	"github.com/google/uuid"
)

type UserModel struct {
	ID           uuid.UUID `db:"id"`
	Nickname     string    `db:"nickname"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type ArtistModel struct {
	ID           uuid.UUID `db:"id"`
	UserID       uuid.UUID `db:"user_id"`
	AvatarFileID *string   `db:"avatar_file_id"`
	AudioFileID  *string   `db:"audio_file_id"`
	Description  *string   `db:"description"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

type GenreModel struct {
	ID   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}

type ArtistGenreModel struct {
	ArtistID uuid.UUID `db:"artist_id"`
	GenreID  uuid.UUID `db:"genre_id"`
}

type ArtistViewModel struct {
	ID             uuid.UUID `db:"id"`
	ViewerArtistID uuid.UUID `db:"viewer_artist_id"`
	ViewedArtistID uuid.UUID `db:"viewed_artist_id"`
	Action         string    `db:"action"`
	CreatedAt      time.Time `db:"created_at"`
}

type NewsModel struct {
	ID          uuid.UUID  `db:"id"`
	ArtistID    uuid.UUID  `db:"artist_id"`
	Title       string     `db:"title"`
	Content     string     `db:"content"`
	ImageFileID *string    `db:"image_file_id"`
	AudioFileID *string    `db:"audio_file_id"`
	Status      string     `db:"status"`
	PublishedAt *time.Time `db:"published_at"`
	ExpiresAt   *time.Time `db:"expires_at"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
}

type NewsPlanModel struct {
	ID           uuid.UUID `db:"id"`
	Name         string    `db:"name"`
	DurationDays int       `db:"duration_days"`
	PriceCents   int       `db:"price_cents"`
}

type PaymentModel struct {
	ID                uuid.UUID `db:"id"`
	UserID            uuid.UUID `db:"user_id"`
	Provider          string    `db:"provider"`
	Amount            int       `db:"amount"`
	Status            string    `db:"status"`
	ExternalPaymentID *string   `db:"external_payment_id"`
	CreatedAt         time.Time `db:"created_at"`
	UpdatedAt         time.Time `db:"updated_at"`
}

type NewsPromotionModel struct {
	ID        uuid.UUID  `db:"id"`
	NewsID    uuid.UUID  `db:"news_id"`
	PlanID    uuid.UUID  `db:"plan_id"`
	PaymentID uuid.UUID  `db:"payment_id"`
	StartsAt  *time.Time `db:"starts_at"`
	EndsAt    *time.Time `db:"ends_at"`
	CreatedAt time.Time  `db:"created_at"`
}
