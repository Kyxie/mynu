package httpapi

import (
	"errors"
	"net/http"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) account(w http.ResponseWriter, _ *http.Request, u model.User) {
	preferences, err := s.app.Preferences(u)
	writeResult(w, struct {
		model.User
		Preferences model.Preferences `json:"preferences"`
	}{u, preferences}, err)
}

func (s *controller) updatePreferences(w http.ResponseWriter, r *http.Request, u model.User) {
	var changes model.PreferenceChanges
	if !readJSON(w, r, &changes) {
		return
	}
	if !changes.Valid() {
		http.Error(w, "invalid-form", http.StatusBadRequest)
		return
	}
	preferences, err := s.app.UpdatePreferences(u, changes)
	writeResult(w, preferences, err)
}

func (s *controller) accounts(w http.ResponseWriter, _ *http.Request, u model.User) {
	accounts, err := s.app.Accounts(u)
	writeResult(w, accounts, err)
}

func (s *controller) blockAccount(w http.ResponseWriter, r *http.Request, u model.User) {
	writeNoContent(w, s.app.SetAccountBlocked(u, r.PathValue("user"), r.Method == http.MethodPut))
}

func (s *controller) updateAccount(w http.ResponseWriter, r *http.Request, u model.User) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "invalid-form", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	var name *string
	if r.PostForm.Has("name") {
		value, err := service.Name(r.PostForm.Get("name"))
		if err != nil {
			writeError(w, err)
			return
		}
		name = &value
	}
	var photo []byte
	f, _, err := r.FormFile("photo")
	if err == nil {
		defer f.Close()
		var ok bool
		photo, ok = readJPEG(w, f, 512)
		if !ok {
			return
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		http.Error(w, "invalid-photo", 400)
		return
	}
	if name == nil && photo == nil {
		http.Error(w, "invalid-form", 400)
		return
	}

	updated, err := s.app.UpdateAccount(u, name, photo)
	writeResult(w, updated, err)
}

func (s *controller) deleteAccount(w http.ResponseWriter, _ *http.Request, u model.User) {
	if err := s.app.DeleteAccount(u); err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, s.auth.ExpiredCookie())
	w.WriteHeader(http.StatusNoContent)
}

func (s *controller) accountAvatar(w http.ResponseWriter, r *http.Request, u model.User) {
	path, err := s.app.AvatarPhoto(r.PathValue("id"), u.Avatar)
	servePhoto(w, r, path, err)
}
