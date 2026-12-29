package httpapi

import (
	"errors"
	"net/http"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) access(preview bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Token, Name string }
		if !readJSON(w, r, &input) {
			return
		}
		u, err := s.currentUser(r)
		if err != nil && !errors.Is(err, service.ErrSignInRequired) {
			writeError(w, err)
			return
		}
		if preview {
			link, err := s.app.PreviewInvitation(u, input.Token)
			writeResult(w, link, err)
			return
		}
		result, err := s.app.AcceptInvitation(u, input.Token, input.Name)
		writeResult(w, result, err)
	}
}

func (s *controller) invite(w http.ResponseWriter, r *http.Request, u model.User) {
	menuID := r.PathValue("menu")
	if menuID == "" && !u.Admin {
		writeError(w, service.ErrAdminRequired)
		return
	}
	var input struct{ Email string }
	if !readJSON(w, r, &input) {
		return
	}
	writeNoContent(w, s.app.Invite(u, menuID, input.Email))
}

func (s *controller) pendingMenus(w http.ResponseWriter, _ *http.Request, u model.User) {
	menus, err := s.app.PendingMenus(u)
	writeResult(w, menus, err)
}

func (s *controller) pendingRegistrations(w http.ResponseWriter, _ *http.Request, u model.User) {
	emails, err := s.app.PendingRegistrations(u)
	writeResult(w, emails, err)
}

func (s *controller) revokeRegistration(w http.ResponseWriter, r *http.Request, u model.User) {
	if !u.Admin {
		writeError(w, service.ErrAdminRequired)
		return
	}
	var input struct{ Email string }
	if !readJSON(w, r, &input) {
		return
	}
	writeNoContent(w, s.app.RevokeRegistration(u, input.Email))
}

func (s *controller) revokeMenuInvitation(w http.ResponseWriter, r *http.Request, u model.User) {
	var input struct{ Email string }
	if !readJSON(w, r, &input) {
		return
	}
	writeNoContent(w, s.app.RevokeMenuInvitation(u, r.PathValue("menu"), input.Email))
}

func (s *controller) acceptMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	writeNoContent(w, s.app.AcceptMenu(r.PathValue("menu"), u))
}
