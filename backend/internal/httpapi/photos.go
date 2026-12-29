package httpapi

import (
	"bytes"
	"errors"
	"image/jpeg"
	"io"
	"net/http"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) photo(w http.ResponseWriter, r *http.Request, u model.User) {
	path, err := s.app.DishPhoto(r.PathValue("id"), u.ID)
	servePhoto(w, r, path, err)
}

func servePhoto(w http.ResponseWriter, r *http.Request, path string, err error) {
	if errors.Is(err, service.ErrPhotoNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, path)
}

func readJPEG(w http.ResponseWriter, f io.Reader, maxSize int) ([]byte, bool) {
	photo, err := io.ReadAll(f)
	cfg, decodeErr := jpeg.DecodeConfig(bytes.NewReader(photo))
	if err != nil || decodeErr != nil || cfg.Width > maxSize || cfg.Height > maxSize {
		http.Error(w, "invalid-photo", 400)
		return nil, false
	}
	if _, err = jpeg.Decode(bytes.NewReader(photo)); err != nil {
		http.Error(w, "invalid-photo", 400)
		return nil, false
	}
	return photo, true
}
