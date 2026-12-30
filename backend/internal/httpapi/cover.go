package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"time"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) generateCover(w http.ResponseWriter, r *http.Request, u model.User) {
	menu := r.PathValue("menu")
	if err := s.app.CheckMenuEditor(menu, u.ID); err != nil {
		writeError(w, err)
		return
	}
	if s.cover == nil {
		http.Error(w, "cover-not-configured", http.StatusServiceUnavailable)
		return
	}
	if !readPhotoForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()
	var details model.DishDetails
	if err := json.Unmarshal([]byte(r.PostFormValue("details")), &details); err != nil {
		writeError(w, service.ErrInvalidDish)
		return
	}
	photo, ok := optionalJPEG(w, r, "photo")
	if !ok {
		return
	}
	if id := r.PostFormValue("dish"); photo == nil && id != "" {
		var err error
		photo, err = s.app.CoverSource(menu, id, u.ID)
		if err != nil {
			writeError(w, err)
			return
		}
	}
	prompt, plate, err := service.CoverPrompt(r.PostFormValue("name"), details, photo != nil)
	if err != nil {
		writeError(w, err)
		return
	}
	var reference []byte
	if photo != nil {
		reference, err = fs.ReadFile(s.assets, "plates/"+plate+".webp")
		if err != nil {
			http.Error(w, "cover-generation-failed", http.StatusBadGateway)
			return
		}
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(125 * time.Second))
	image, err := s.cover.Generate(r.Context(), prompt, photo, reference)
	if errors.Is(err, service.ErrCoverQuota) {
		http.Error(w, service.ErrCoverQuota.Error(), http.StatusServiceUnavailable)
		return
	}
	if err != nil {
		http.Error(w, "cover-generation-failed", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(image)
}
