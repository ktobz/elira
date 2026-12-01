package httpapi

import (
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"elira/internal/platform/apperr"
	"elira/internal/platform/httpx"
)

type mediaResponse struct {
	URL string `json:"url"`
}

func (s *Server) uploadMedia(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.identity(r); err != nil {
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		return apperr.Validation("invalid_upload", "expected a multipart form with a file field")
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return apperr.Validation("missing_file", "include the image in the 'file' field")
	}
	defer file.Close()

	if !allowedImageHeader(header) {
		return apperr.Validation("invalid_image", "upload a JPEG or PNG image")
	}
	url, err := s.Media.Save(file)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, mediaResponse{URL: url})
	return nil
}

func allowedImageHeader(h *multipart.FileHeader) bool {
	ct := strings.ToLower(h.Header.Get("Content-Type"))
	return ct == "image/jpeg" || ct == "image/png" || ct == "image/jpg" || ct == "application/octet-stream"
}

func (s *Server) serveMedia(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	path, ok := s.Media.Path(name)
	if !ok {
		httpx.WriteErr(w, r, apperr.NotFound("media not found"))
		return
	}
	if _, err := os.Stat(path); err != nil {
		httpx.WriteErr(w, r, apperr.NotFound("media not found"))
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	switch {
	case strings.HasSuffix(name, ".png"):
		w.Header().Set("Content-Type", "image/png")
	case strings.HasSuffix(name, ".jpg"):
		w.Header().Set("Content-Type", "image/jpeg")
	case strings.HasSuffix(name, ".wav"):
		w.Header().Set("Content-Type", "audio/wav")
	case strings.HasSuffix(name, ".mp3"):
		w.Header().Set("Content-Type", "audio/mpeg")
	case strings.HasSuffix(name, ".ogg"):
		w.Header().Set("Content-Type", "audio/ogg")
	}
	http.ServeFile(w, r, filepath.Clean(path))
}

func (s *Server) uploadVoice(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.identity(r); err != nil {
		return err
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		return apperr.Validation("invalid_upload", "expected a multipart form with a file field")
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return apperr.Validation("missing_file", "include the clip in the 'file' field")
	}
	defer file.Close()

	url, err := s.Media.SaveVoice(file)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, mediaResponse{URL: url})
	return nil
}