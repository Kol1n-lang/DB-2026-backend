package file

import (
	"mime/multipart"
	"path/filepath"
	"strings"
)

func GetFileExtension(header *multipart.FileHeader) string {
	ext := filepath.Ext(header.Filename)
	return strings.TrimPrefix(ext, ".")
}

func GetContentTypeByExtension(ext string) string {
	switch strings.ToLower(ext) {
	case "jpg", "jpeg":
		return "image/jpeg"
	case "png":
		return "image/png"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	case "mp3":
		return "audio/mpeg"
	case "wav":
		return "audio/wav"
	case "ogg":
		return "audio/ogg"
	case "m4a":
		return "audio/mp4"
	default:
		return "application/octet-stream"
	}
}

func GeneratePhotoKey(userID string, extension string) string {
	return "photos/" + userID + "." + extension
}

func GenerateMusicKey(userID string, extension string) string {
	return "music/" + userID + "." + extension
}

func GenerateNewsImageKey(newsID string, extension string) string {
	return "news/photos/" + newsID + "." + extension
}

func GenerateNewsAudioKey(newsID string, extension string) string {
	return "news/audio/" + newsID + "." + extension
}
