package artist

import (
	"github.com/google/uuid"
)

type CreateArtistReq struct {
	Description string      `json:"description"`
	GenreIDs    []uuid.UUID `json:"genre_ids"`
}

type UpdateArtistReq struct {
	Description *string     `json:"description,omitempty"`
	GenreIDs    []uuid.UUID `json:"genre_ids,omitempty"`
}

type ArtistResp struct {
	ID          uuid.UUID   `json:"id"`
	AvatarURL   string      `json:"avatar_url"`
	AudioURL    string      `json:"audio_url,omitempty"`
	Description string      `json:"description,omitempty"`
	Genres      []GenreInfo `json:"genres,omitempty"`
	CreatedAt   string      `json:"created_at"`
	UpdatedAt   string      `json:"updated_at"`
}

type GenreInfo struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ErrorResp struct {
	Error string `json:"error"`
}

type ArtistActionReq struct {
	Action string `json:"action" validate:"required,oneof=like skip"`
}
