package httpapi

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) currentUser(r *http.Request) (model.User, error) {
	account, err := s.auth.CurrentAccount(r)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, service.ErrSignInRequired
	}
	if err != nil {
		return model.User{}, err
	}
	return s.app.Account(account)
}

func (s *controller) authenticated(handle func(http.ResponseWriter, *http.Request, model.User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			writeError(w, err)
			return
		}
		handle(w, r, u)
	}
}

func (s *controller) signIn(resend bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Email string }
		if !readJSON(w, r, &input) {
			return
		}
		err := s.auth.RequestCode(r.Context(), input.Email, resend)
		switch {
		case errors.Is(err, auth.ErrInvalidEmail):
			http.Error(w, "invalid-email", 400)
		case err != nil:
			writeError(w, err)
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	}
}

func (s *controller) verifyCode(w http.ResponseWriter, r *http.Request) {
	var input struct{ Email, Code string }
	if !readJSON(w, r, &input) {
		return
	}
	login, err := s.auth.VerifyCode(r, input.Email, input.Code)
	if errors.Is(err, auth.ErrInvalidCode) {
		http.Error(w, "invalid-code", 400)
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, login.Cookie)
	writeJSON(w, struct {
		User               auth.Account `json:"user"`
		ResendAfterSeconds int64        `json:"resendAfterSeconds"`
	}{login.Account, login.ResendAfterSeconds})
}

func (s *controller) signOut(w http.ResponseWriter, r *http.Request) {
	if err := s.auth.RevokeSession(r); err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, s.auth.ExpiredCookie())
	w.WriteHeader(http.StatusNoContent)
}
