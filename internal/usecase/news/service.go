package news

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"MyStartApp/internal/domain"
	"MyStartApp/internal/infrastructure/s3"
	"MyStartApp/internal/pkg/file"

	"github.com/google/uuid"
)

type NewsRepository interface {
	CreateNews(ctx context.Context, news *domain.News) error
	GetNewsByID(ctx context.Context, newsID uuid.UUID) (*domain.News, error)
	UpdateNews(ctx context.Context, news *domain.News) error
	DeleteNews(ctx context.Context, newsID uuid.UUID) error
	GetPublishedNews(ctx context.Context, limit, offset int) ([]*domain.News, int, error)
	GetNewsByArtistID(ctx context.Context, artistID uuid.UUID, limit, offset int) ([]*domain.News, int, error)
	PublishNews(ctx context.Context, newsID uuid.UUID) error
}

type ArtistRepository interface {
	GetArtistByUserID(ctx context.Context, userID uuid.UUID) (*domain.Artist, error)
}

type Service struct {
	newsRepo   NewsRepository
	artistRepo ArtistRepository
	s3Client   *s3.Client
	bucketURL  string
}

func NewService(
	newsRepo NewsRepository,
	artistRepo ArtistRepository,
	s3Client *s3.Client,
	bucketURL string,
) *Service {
	return &Service{
		newsRepo:   newsRepo,
		artistRepo: artistRepo,
		s3Client:   s3Client,
		bucketURL:  bucketURL,
	}
}

func (s *Service) GetArtistByUserID(ctx context.Context, userID uuid.UUID) (*domain.Artist, error) {
	return s.artistRepo.GetArtistByUserID(ctx, userID)
}

func (s *Service) CreateNews(ctx context.Context, input CreateNewsInput) (*NewsOutput, error) {
	artist, err := s.artistRepo.GetArtistByUserID(ctx, input.UserID)
	if err != nil {
		return nil, errors.New("artist profile not found")
	}

	newsID := uuid.New()

	var imageFileID, audioFileID string
	var imageURL, audioURL string

	if len(input.Image) > 0 && input.ImageExt != "" {
		imageKey := file.GenerateNewsImageKey(newsID.String(), input.ImageExt)
		contentType := file.GetContentTypeByExtension(input.ImageExt)

		imageReader := bytes.NewReader(input.Image)

		err = s.s3Client.Upload(ctx, imageKey, imageReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload news image: %w", err)
		}

		imageFileID = imageKey
		imageURL = fmt.Sprintf("%s/%s", s.bucketURL, imageKey)
	}

	if len(input.Audio) > 0 && input.AudioExt != "" {
		audioKey := file.GenerateNewsAudioKey(newsID.String(), input.AudioExt)
		contentType := file.GetContentTypeByExtension(input.AudioExt)

		audioReader := bytes.NewReader(input.Audio)

		err = s.s3Client.Upload(ctx, audioKey, audioReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload news audio: %w", err)
		}

		audioFileID = audioKey
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, audioKey)
	}

	news := &domain.News{
		ID:          newsID,
		ArtistID:    artist.ID,
		Title:       input.Title,
		Content:     input.Content,
		ImageFileID: &imageFileID,
		AudioFileID: &audioFileID,
		Status:      domain.NewsStatusDraft,
	}

	err = s.newsRepo.CreateNews(ctx, news)
	if err != nil {
		return nil, err
	}

	return &NewsOutput{
		ID:        news.ID,
		ArtistID:  news.ArtistID,
		Title:     news.Title,
		Content:   news.Content,
		ImageURL:  imageURL,
		AudioURL:  audioURL,
		Status:    string(news.Status),
		CreatedAt: news.CreatedAt.Format(time.RFC3339),
		UpdatedAt: news.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) UpdateNews(ctx context.Context, input UpdateNewsInput) (*NewsOutput, error) {
	artist, err := s.artistRepo.GetArtistByUserID(ctx, input.UserID)
	if err != nil {
		return nil, errors.New("artist profile not found")
	}

	existingNews, err := s.newsRepo.GetNewsByID(ctx, input.NewsID)
	if err != nil {
		return nil, err
	}

	if existingNews.ArtistID != artist.ID {
		return nil, errors.New("you don't have permission to edit this news")
	}

	if existingNews.Status != domain.NewsStatusDraft {
		return nil, errors.New("cannot edit news in current status")
	}

	var imageFileID, audioFileID string
	var imageURL, audioURL string

	if len(input.Image) > 0 && input.ImageExt != "" {
		if existingNews.ImageFileID != nil && *existingNews.ImageFileID != "" {
			_ = s.s3Client.Delete(ctx, *existingNews.ImageFileID)
		}

		imageKey := file.GenerateNewsImageKey(existingNews.ID.String(), input.ImageExt)
		contentType := file.GetContentTypeByExtension(input.ImageExt)

		imageReader := bytes.NewReader(input.Image)

		err = s.s3Client.Upload(ctx, imageKey, imageReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload news image: %w", err)
		}

		imageFileID = imageKey
		imageURL = fmt.Sprintf("%s/%s", s.bucketURL, imageKey)
	} else if existingNews.ImageFileID != nil {
		imageFileID = *existingNews.ImageFileID
		imageURL = fmt.Sprintf("%s/%s", s.bucketURL, imageFileID)
	}

	if len(input.Audio) > 0 && input.AudioExt != "" {
		if existingNews.AudioFileID != nil && *existingNews.AudioFileID != "" {
			_ = s.s3Client.Delete(ctx, *existingNews.AudioFileID)
		}

		audioKey := file.GenerateNewsAudioKey(existingNews.ID.String(), input.AudioExt)
		contentType := file.GetContentTypeByExtension(input.AudioExt)

		audioReader := bytes.NewReader(input.Audio)

		err = s.s3Client.Upload(ctx, audioKey, audioReader, contentType)
		if err != nil {
			return nil, fmt.Errorf("failed to upload news audio: %w", err)
		}

		audioFileID = audioKey
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, audioKey)
	} else if existingNews.AudioFileID != nil {
		audioFileID = *existingNews.AudioFileID
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, audioFileID)
	}

	existingNews.Title = input.Title
	existingNews.Content = input.Content
	if imageFileID != "" {
		existingNews.ImageFileID = &imageFileID
	}
	if audioFileID != "" {
		existingNews.AudioFileID = &audioFileID
	}

	err = s.newsRepo.UpdateNews(ctx, existingNews)
	if err != nil {
		return nil, err
	}

	return &NewsOutput{
		ID:        existingNews.ID,
		ArtistID:  existingNews.ArtistID,
		Title:     existingNews.Title,
		Content:   existingNews.Content,
		ImageURL:  imageURL,
		AudioURL:  audioURL,
		Status:    string(existingNews.Status),
		CreatedAt: existingNews.CreatedAt.Format(time.RFC3339),
		UpdatedAt: existingNews.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) DeleteNews(ctx context.Context, userID, newsID uuid.UUID) error {
	artist, err := s.artistRepo.GetArtistByUserID(ctx, userID)
	if err != nil {
		return errors.New("artist profile not found")
	}

	existingNews, err := s.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return err
	}

	if existingNews.ArtistID != artist.ID {
		return errors.New("you don't have permission to delete this news")
	}

	if existingNews.ImageFileID != nil && *existingNews.ImageFileID != "" {
		_ = s.s3Client.Delete(ctx, *existingNews.ImageFileID)
	}
	if existingNews.AudioFileID != nil && *existingNews.AudioFileID != "" {
		_ = s.s3Client.Delete(ctx, *existingNews.AudioFileID)
	}

	err = s.newsRepo.DeleteNews(ctx, newsID)
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) GetPublishedNews(ctx context.Context, limit, offset int) (*NewsListOutput, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	newsList, total, err := s.newsRepo.GetPublishedNews(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	var result []NewsOutput
	for _, news := range newsList {
		var imageURL, audioURL string

		if news.ImageFileID != nil && *news.ImageFileID != "" {
			imageURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.ImageFileID)
		}
		if news.AudioFileID != nil && *news.AudioFileID != "" {
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.AudioFileID)
		}

		result = append(result, NewsOutput{
			ID:        news.ID,
			ArtistID:  news.ArtistID,
			Title:     news.Title,
			Content:   news.Content,
			ImageURL:  imageURL,
			AudioURL:  audioURL,
			Status:    string(news.Status),
			CreatedAt: news.CreatedAt.Format(time.RFC3339),
			UpdatedAt: news.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &NewsListOutput{
		News:    result,
		Total:   total,
		HasMore: offset+limit < total,
	}, nil
}

func (s *Service) GetMyNews(ctx context.Context, userID uuid.UUID, limit, offset int) (*NewsListOutput, error) {
	artist, err := s.artistRepo.GetArtistByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("artist profile not found")
	}

	newsList, total, err := s.newsRepo.GetNewsByArtistID(ctx, artist.ID, limit, offset)
	if err != nil {
		return nil, err
	}

	var result []NewsOutput
	for _, news := range newsList {
		var imageURL, audioURL string

		if news.ImageFileID != nil && *news.ImageFileID != "" {
			imageURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.ImageFileID)
		}
		if news.AudioFileID != nil && *news.AudioFileID != "" {
			audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.AudioFileID)
		}

		result = append(result, NewsOutput{
			ID:        news.ID,
			ArtistID:  news.ArtistID,
			Title:     news.Title,
			Content:   news.Content,
			ImageURL:  imageURL,
			AudioURL:  audioURL,
			Status:    string(news.Status),
			CreatedAt: news.CreatedAt.Format(time.RFC3339),
			UpdatedAt: news.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &NewsListOutput{
		News:    result,
		Total:   total,
		HasMore: offset+limit < total,
	}, nil
}

func (s *Service) GetNewsByID(ctx context.Context, newsID uuid.UUID) (*NewsOutput, error) {
	news, err := s.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	var imageURL, audioURL string

	if news.ImageFileID != nil && *news.ImageFileID != "" {
		imageURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.ImageFileID)
	}
	if news.AudioFileID != nil && *news.AudioFileID != "" {
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *news.AudioFileID)
	}

	return &NewsOutput{
		ID:        news.ID,
		ArtistID:  news.ArtistID,
		Title:     news.Title,
		Content:   news.Content,
		ImageURL:  imageURL,
		AudioURL:  audioURL,
		Status:    string(news.Status),
		CreatedAt: news.CreatedAt.Format(time.RFC3339),
		UpdatedAt: news.UpdatedAt.Format(time.RFC3339),
	}, nil
}

func (s *Service) PublishNews(ctx context.Context, userID, newsID uuid.UUID) (*NewsOutput, error) {
	artist, err := s.artistRepo.GetArtistByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("artist profile not found")
	}

	existingNews, err := s.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	if existingNews.ArtistID != artist.ID {
		return nil, errors.New("you don't have permission to publish this news")
	}

	if existingNews.Status != domain.NewsStatusDraft {
		return nil, errors.New("news must be in DRAFT status to publish")
	}

	err = s.newsRepo.PublishNews(ctx, newsID)
	if err != nil {
		return nil, err
	}

	updatedNews, err := s.newsRepo.GetNewsByID(ctx, newsID)
	if err != nil {
		return nil, err
	}

	var imageURL, audioURL string
	if updatedNews.ImageFileID != nil && *updatedNews.ImageFileID != "" {
		imageURL = fmt.Sprintf("%s/%s", s.bucketURL, *updatedNews.ImageFileID)
	}
	if updatedNews.AudioFileID != nil && *updatedNews.AudioFileID != "" {
		audioURL = fmt.Sprintf("%s/%s", s.bucketURL, *updatedNews.AudioFileID)
	}

	return &NewsOutput{
		ID:        updatedNews.ID,
		ArtistID:  updatedNews.ArtistID,
		Title:     updatedNews.Title,
		Content:   updatedNews.Content,
		ImageURL:  imageURL,
		AudioURL:  audioURL,
		Status:    string(updatedNews.Status),
		CreatedAt: updatedNews.CreatedAt.Format(time.RFC3339),
		UpdatedAt: updatedNews.UpdatedAt.Format(time.RFC3339),
	}, nil
}
