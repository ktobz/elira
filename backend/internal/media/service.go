// Package media stores profile photos on local disk for the vertical slice.
// Object storage (S3-compatible) replaces the directory in production without
// changing the API: the handler only depends on Save and Path.
package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"elira/internal/platform/apperr"
)

const MaxUploadBytes = 8 << 20
const MaxVoiceBytes = 12 << 20

type Service struct {
	dir     string
	baseURL string
}

var namePattern = regexp.MustCompile(`^[a-f0-9-]{36}\.(jpg|png|wav|mp3|ogg)$`)

func New(dir, baseURL string) (*Service, error) {
	if dir == "" {
		dir = "./data/media"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("media: create dir: %w", err)
	}
	return &Service{dir: dir, baseURL: strings.TrimRight(baseURL, "/")}, nil
}

// Save validates the bytes as a real JPEG or PNG (magic bytes + decode config),
// enforces sane dimensions, writes the file and returns a public URL.
func (s *Service) Save(r io.Reader) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxUploadBytes+1))
	if err != nil {
		return "", apperr.Validation("invalid_upload", "could not read the upload")
	}
	if len(raw) == 0 {
		return "", apperr.Validation("empty_upload", "the uploaded file is empty")
	}
	if len(raw) > MaxUploadBytes {
		return "", apperr.Validation("upload_too_large", "images are limited to 8MB")
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return "", apperr.Validation("invalid_image", "upload a JPEG or PNG image")
	}
	if cfg.Width < 200 || cfg.Height < 200 {
		return "", apperr.Validation("image_too_small", "images must be at least 200x200 pixels")
	}
	if cfg.Width > 8000 || cfg.Height > 8000 {
		return "", apperr.Validation("image_too_large", "images must be at most 8000x8000 pixels")
	}

	ext := ""
	switch format {
	case "jpeg":
		ext = ".jpg"
	case "png":
		ext = ".png"
	default:
		return "", apperr.Validation("invalid_image", "upload a JPEG or PNG image")
	}

	name := uuid.NewString() + ext
	path := filepath.Join(s.dir, name)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return "", apperr.Internal(err)
	}
	return s.baseURL + "/media/" + name, nil
}

// Path resolves a stored media name, rejecting anything that is not a generated
// identifier with an allowed extension. This prevents path traversal.
func (s *Service) Path(name string) (string, bool) {
	if !namePattern.MatchString(name) {
		return "", false
	}
	return filepath.Join(s.dir, name), true
}

func (s *Service) Dir() string { return s.dir }

// SaveVoice validates WAV, MP3 or OGG magic bytes and stores the clip. Duration
// is supplied by the client with the message and is not trusted for billing.
func (s *Service) SaveVoice(r io.Reader) (string, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxVoiceBytes+1))
	if err != nil {
		return "", apperr.Validation("invalid_upload", "could not read the upload")
	}
	if len(raw) == 0 {
		return "", apperr.Validation("empty_upload", "the uploaded clip is empty")
	}
	if len(raw) > MaxVoiceBytes {
		return "", apperr.Validation("upload_too_large", "voice notes are limited to 12MB")
	}

	ext := ""
	switch {
	case len(raw) >= 12 && string(raw[0:4]) == "RIFF" && string(raw[8:12]) == "WAVE":
		ext = ".wav"
	case len(raw) >= 3 && string(raw[0:3]) == "ID3":
		ext = ".mp3"
	case len(raw) >= 2 && raw[0] == 0xFF && raw[1]&0xE0 == 0xE0:
		ext = ".mp3"
	case len(raw) >= 4 && string(raw[0:4]) == "OggS":
		ext = ".ogg"
	default:
		return "", apperr.Validation("invalid_audio", "upload a WAV, MP3 or OGG clip")
	}

	name := uuid.NewString() + ext
	if err := os.WriteFile(filepath.Join(s.dir, name), raw, 0o644); err != nil {
		return "", apperr.Internal(err)
	}
	return s.baseURL + "/media/" + name, nil
}