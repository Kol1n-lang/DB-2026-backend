package artist

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/infrastructure/s3"
	"MyStartApp/internal/pkg/file"

	"github.com/google/uuid"
)

type ArtistRepository interface {
	CheckArtistExists(ctx context.Context, userID uuid.UUID) (bool, error)
	CreateArtist(ctx context.Context, artist *domain.Artist) error
	GetArtistByUserID(ctx context.Context, userID uuid.UUID) (*domain.Artist, error)
	GetArtistByID(ctx context.Context, artistID uuid.UUID) (*domain.Artist, error)
	UpdateArtist(ctx context.Context, artist *domain.Artist) error
	DeleteArtist(ctx context.Context, userID uuid.UUID) error

	AddArtistGenres(ctx context.Context, artistID uuid.UUID, genreIDs []uuid.UUID) error
	RemoveArtistLike(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID) error
	GetArtistGenres(ctx context.Context, artistID uuid.UUID) ([]domain.Genre, error)
	DeleteArtistGenres(ctx context.Context, artistID uuid.UUID) error
	GetAllGenres(ctx context.Context) ([]domain.Genre, error)

	GetArtistsForDiscovery(ctx context.Context, viewerUserID uuid.UUID, limit int) ([]*domain.Artist, error)
	AddArtistView(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID, action string) error
	GetLikedArtists(ctx context.Context, viewerUserID uuid.UUID) ([]*domain.Artist, error)
	GetWhoLikedMe(ctx context.Context, myArtistID uuid.UUID) ([]*domain.User, error)
}

type Service struct {
	repo      ArtistRepository
	s3Client  *s3.Client
	bucketURL string
}

func NewService(repo ArtistRepository, s3Client *s3.Client, bucketURL string) *Service {
	return &Service{
		repo:      repo,
		s3Client:  s3Client,
		bucketURL: bucketURL,
	}
}

func (s *Service) CreateArtist(ctx context.Context, input CreateArtistInput) (*ArtistOutput, error) {
	exists, err := s.repo.CheckArtistExists(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("artist profile already exists")
	}

	var avatarFileID, audioFileID string
	var avatarURL, audioURL string

	if len(input.Avatar) > 0 && input.AvatarExt != "" {
		avatarKey := file.GeneratePhotoKey(input.UserID.String(), input.AvatarExt)
		contentType := file.GetContentTypeByExtension(input.AvatarExt)

		avatarReader := bytes.NewReader(input.Avatar)

		err = s.s3Client.Upload(ctx, avatarKey, avatarReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload avatar: %w", err)
		}

		avatarFileID = avatarKey
		avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, avatarKey)
	}

	if len(input.Audio) > 0 && input.AudioExt != "" {
		audioKey := file.GenerateMusicKey(input.UserID.String(), input.AudioExt)
		contentType := file.GetContentTypeByExtension(input.AudioExt)

		audioReader := bytes.NewReader(input.Audio)

		err = s.s3Client.Upload(ctx, audioKey, audioReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload audio: %w", err)
		}

		audioFileID = audioKey
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, audioKey)
	}

	artist := &domain.Artist{
		UserID:       input.UserID,
		AvatarFileID: &avatarFileID,
		AudioFileID:  &audioFileID,
		Description:  &input.Description,
	}

	err = s.repo.CreateArtist(ctx, artist)
	if err != nil {
		return nil, err
	}

	if len(input.GenreIDs) > 0 {
		err = s.repo.AddArtistGenres(ctx, artist.ID, input.GenreIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to add genres: %w", err)
		}
	}

	genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
	if err != nil {
		return nil, err
	}

	return &ArtistOutput{
		ID:          artist.ID,
		UserID:      artist.UserID,
		Nickname:    artist.Nickname,
		AvatarURL:   avatarURL,
		AudioURL:    audioURL,
		Description: input.Description,
		Genres:      genres,
		CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) UpdateArtist(ctx context.Context, input UpdateArtistInput) (*ArtistOutput, error) {
	existingArtist, err := s.repo.GetArtistByUserID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	var avatarFileID string
	var audioFileID string
	var avatarURL string
	var audioURL string
	var description string

	if len(input.Avatar) > 0 && input.AvatarExt != "" {
		newAvatarKey := file.GeneratePhotoKey(input.UserID.String(), input.AvatarExt)
		contentType := file.GetContentTypeByExtension(input.AvatarExt)

		avatarReader := bytes.NewReader(input.Avatar)

		err = s.s3Client.Upload(ctx, newAvatarKey, avatarReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload avatar: %w", err)
		}

		if existingArtist.AvatarFileID != nil && *existingArtist.AvatarFileID != "" {
			if *existingArtist.AvatarFileID != newAvatarKey {
				_ = s.s3Client.Delete(ctx, *existingArtist.AvatarFileID)
			}
		}

		avatarFileID = newAvatarKey
		avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, newAvatarKey)
	} else {
		if existingArtist.AvatarFileID != nil {
			avatarFileID = *existingArtist.AvatarFileID
			avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, avatarFileID)
		}
	}

	if len(input.Audio) > 0 && input.AudioExt != "" {
		newAudioKey := file.GenerateMusicKey(input.UserID.String(), input.AudioExt)
		contentType := file.GetContentTypeByExtension(input.AudioExt)

		audioReader := bytes.NewReader(input.Audio)

		err = s.s3Client.Upload(ctx, newAudioKey, audioReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload audio: %w", err)
		}

		if existingArtist.AudioFileID != nil && *existingArtist.AudioFileID != "" {
			if *existingArtist.AudioFileID != newAudioKey {
				_ = s.s3Client.Delete(ctx, *existingArtist.AudioFileID)
			}
		}

		audioFileID = newAudioKey
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, newAudioKey)
	} else {
		if existingArtist.AudioFileID != nil {
			audioFileID = *existingArtist.AudioFileID
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, audioFileID)
		}
	}

	if input.Description != nil {
		description = *input.Description
	} else {
		if existingArtist.Description != nil {
			description = *existingArtist.Description
		}
	}

	artist := &domain.Artist{
		ID:           existingArtist.ID,
		UserID:       input.UserID,
		AvatarFileID: &avatarFileID,
		AudioFileID:  &audioFileID,
		Description:  &description,
		CreatedAt:    existingArtist.CreatedAt,
		UpdatedAt:    time.Now(),
	}

	err = s.repo.UpdateArtist(ctx, artist)
	if err != nil {
		return nil, err
	}

	if input.GenreIDs != nil {
		err = s.repo.DeleteArtistGenres(ctx, artist.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to delete old genres: %w", err)
		}

		if len(input.GenreIDs) > 0 {
			err = s.repo.AddArtistGenres(ctx, artist.ID, input.GenreIDs)
			if err != nil {
				return nil, fmt.Errorf("failed to add new genres: %w", err)
			}
		}
	}

	genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
	if err != nil {
		return nil, err
	}

	return &ArtistOutput{
		ID:          artist.ID,
		UserID:      artist.UserID,
		Nickname:    artist.Nickname,
		AvatarURL:   avatarURL,
		AudioURL:    audioURL,
		Description: description,
		Genres:      genres,
		CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) GetArtistByID(ctx context.Context, artistID uuid.UUID) (*ArtistOutput, error) {
	if artistID == uuid.Nil {
		return nil, errors.New("invalid artist id")
	}

	artist, err := s.repo.GetArtistByID(ctx, artistID)
	if err != nil {
		return nil, err
	}

	var avatarURL, audioURL string
	if artist.AvatarFileID != nil && *artist.AvatarFileID != "" {
		avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AvatarFileID)
	}
	if artist.AudioFileID != nil && *artist.AudioFileID != "" {
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AudioFileID)
	}

	description := ""
	if artist.Description != nil {
		description = *artist.Description
	}

	genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
	if err != nil {
		return nil, err
	}

	return &ArtistOutput{
		ID:          artist.ID,
		UserID:      artist.UserID,
		Nickname:    artist.Nickname,
		AvatarURL:   avatarURL,
		AudioURL:    audioURL,
		Description: description,
		Genres:      genres,
		CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) DeleteArtist(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return errors.New("invalid user id")
	}

	exists, err := s.repo.CheckArtistExists(ctx, userID)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("artist not found")
	}

	err = s.repo.DeleteArtist(ctx, userID)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetDiscoveryArtists(ctx context.Context, viewerUserID uuid.UUID, limit int) (*DiscoveryOutput, error) {
	artists, err := s.repo.GetArtistsForDiscovery(ctx, viewerUserID, limit)
	if err != nil {
		return nil, err
	}

	var artistOutputs []ArtistOutput
	for _, artist := range artists {
		var avatarURL, audioURL string
		if artist.AvatarFileID != nil && *artist.AvatarFileID != "" {
			avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AvatarFileID)
		}
		if artist.AudioFileID != nil && *artist.AudioFileID != "" {
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AudioFileID)
		}

		description := ""
		if artist.Description != nil {
			description = *artist.Description
		}

		genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
		if err != nil {
			// Если ошибка - логируем, но продолжаем без жанров
			genres = []domain.Genre{}
		}

		artistOutputs = append(artistOutputs, ArtistOutput{
			ID:          artist.ID,
			UserID:      artist.UserID,
			Nickname:    artist.Nickname,
			AvatarURL:   avatarURL,
			AudioURL:    audioURL,
			Description: description,
			Genres:      genres,
			CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &DiscoveryOutput{
		Artists: artistOutputs,
		HasMore: len(artistOutputs) == limit,
	}, nil
}

func (s *Service) ArtistAction(ctx context.Context, viewerUserID, viewedArtistID uuid.UUID, action string) error {
	if action != "like" && action != "skip" {
		return errors.New("invalid action, must be 'like' or 'skip'")
	}

	artist, err := s.repo.GetArtistByID(ctx, viewedArtistID)
	if err != nil {
		return err
	}
	if artist.UserID == viewerUserID {
		return errors.New("cannot perform action on yourself")
	}

	dbAction := strings.ToUpper(action)
	return s.repo.AddArtistView(ctx, viewerUserID, viewedArtistID, dbAction)
}

func (s *Service) GetLikedArtists(ctx context.Context, viewerUserID uuid.UUID) ([]ArtistOutput, error) {
	artists, err := s.repo.GetLikedArtists(ctx, viewerUserID)
	if err != nil {
		return nil, err
	}

	var result []ArtistOutput
	for _, artist := range artists {
		var avatarURL, audioURL string
		if artist.AvatarFileID != nil && *artist.AvatarFileID != "" {
			avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AvatarFileID)
		}
		if artist.AudioFileID != nil && *artist.AudioFileID != "" {
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AudioFileID)
		}

		description := ""
		if artist.Description != nil {
			description = *artist.Description
		}

		genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
		if err != nil {
			genres = []domain.Genre{}
		}

		result = append(result, ArtistOutput{
			ID:          artist.ID,
			UserID:      artist.UserID,
			Nickname:    artist.Nickname,
			AvatarURL:   avatarURL,
			AudioURL:    audioURL,
			Description: description,
			Genres:      genres,
			CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *Service) GetWhoLikedMe(ctx context.Context, viewerUserID uuid.UUID) ([]ArtistOutput, error) {
	myArtist, err := s.repo.GetArtistByUserID(ctx, viewerUserID)
	if err != nil {
		return []ArtistOutput{}, nil
		//return nil, errors.New("you need to create an artist profile first")
	}

	// Получаем пользователей, которые лайкнули меня
	users, err := s.repo.GetWhoLikedMe(ctx, myArtist.ID)
	if err != nil {
		return []ArtistOutput{}, nil

	}

	var result []ArtistOutput
	for _, user := range users {
		// Получаем профиль артиста для каждого пользователя
		artist, err := s.repo.GetArtistByUserID(ctx, user.ID)
		if err != nil {
			// Если у пользователя нет профиля артиста - пропускаем
			continue
		}

		var avatarURL, audioURL string
		if artist.AvatarFileID != nil && *artist.AvatarFileID != "" {
			avatarURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AvatarFileID)
		}
		if artist.AudioFileID != nil && *artist.AudioFileID != "" {
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *artist.AudioFileID)
		}

		description := ""
		if artist.Description != nil {
			description = *artist.Description
		}

		genres, err := s.repo.GetArtistGenres(ctx, artist.ID)
		if err != nil {
			genres = []domain.Genre{}
		}

		result = append(result, ArtistOutput{
			ID:          artist.ID,
			UserID:      artist.UserID,
			Nickname:    user.Nickname,
			AvatarURL:   avatarURL,
			AudioURL:    audioURL,
			Description: description,
			Genres:      genres,
			CreatedAt:   artist.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   artist.UpdatedAt.Format(time.RFC3339),
		})
	}

	return result, nil
}

func (s *Service) GetAllGenres(ctx context.Context) ([]domain.Genre, error) {
	return s.repo.GetAllGenres(ctx)
}

func (s *Service) RemoveArtistLike(
	ctx context.Context,
	viewerUserID,
	viewedArtistID uuid.UUID,
) error {

	return s.repo.RemoveArtistLike(
		ctx,
		viewerUserID,
		viewedArtistID,
	)
}
