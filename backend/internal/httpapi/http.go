package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"strings"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/service"
)

type controller struct {
	app     *service.Service
	auth    *auth.Service
	assets  fs.FS
	cover   *service.CoverGenerator
	backups *backupRestores
}

func Handler(app *service.Service, authentication *auth.Service, assets fs.FS, cover *service.CoverGenerator) http.Handler {
	s := controller{app: app, auth: authentication, assets: assets, cover: cover, backups: &backupRestores{jobs: make(map[string]*backupRestore)}}
	// The scratch image has no system MIME database.
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	mime.AddExtensionType(".woff", "font/woff")
	mime.AddExtensionType(".woff2", "font/woff2")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sign-in", s.signIn(false))
	mux.HandleFunc("POST /api/sign-in/resend", s.signIn(true))
	mux.HandleFunc("POST /api/sign-in/verify", s.verifyCode)
	mux.HandleFunc("POST /api/sign-out", s.signOut)
	mux.HandleFunc("POST /api/access/preview", s.access(true))
	mux.HandleFunc("POST /api/access/accept", s.access(false))
	mux.HandleFunc("GET /api/account", s.authenticated(s.account))
	mux.HandleFunc("PATCH /api/account", s.authenticated(s.updateAccount))
	mux.HandleFunc("PATCH /api/account/preferences", s.authenticated(s.updatePreferences))
	mux.HandleFunc("GET /api/account/push", s.authenticated(s.pushSettings))
	mux.HandleFunc("PUT /api/account/push", s.authenticated(s.enablePush))
	mux.HandleFunc("DELETE /api/account/push", s.authenticated(s.removePush))
	mux.HandleFunc("DELETE /api/account", s.authenticated(s.deleteAccount))
	mux.HandleFunc("GET /api/account/avatar/{id}", s.authenticated(s.accountAvatar))
	mux.HandleFunc("GET /api/admin/users", s.authenticated(s.accounts))
	mux.HandleFunc("GET /api/admin/avatars/{id}", s.authenticated(s.adminAvatar))
	mux.HandleFunc("PUT /api/admin/users/{user}/block", s.authenticated(s.blockAccount))
	mux.HandleFunc("DELETE /api/admin/users/{user}/block", s.authenticated(s.blockAccount))
	mux.HandleFunc("GET /api/admin/invitations", s.authenticated(s.pendingRegistrations))
	mux.HandleFunc("POST /api/admin/invitations/revoke", s.authenticated(s.revokeRegistration))
	mux.HandleFunc("POST /api/invitations", s.authenticated(s.invite))
	mux.HandleFunc("GET /api/invitations", s.authenticated(s.pendingMenus))
	mux.HandleFunc("POST /api/invitations/{menu}/accept", s.authenticated(s.acceptMenu))
	mux.HandleFunc("GET /api/menus", s.authenticated(s.menuList))
	mux.HandleFunc("GET /api/menus/current", s.authenticated(s.menuSelection))
	mux.HandleFunc("PUT /api/menus/current", s.authenticated(s.selectMenu))
	mux.HandleFunc("POST /api/menus", s.authenticated(s.createMenu))
	mux.HandleFunc("PATCH /api/menus/{menu}", s.authenticated(s.renameMenu))
	mux.HandleFunc("DELETE /api/menus/{menu}", s.authenticated(s.deleteMenu))
	mux.HandleFunc("GET /api/menus/{menu}/members", s.authenticated(s.menuMembers))
	mux.HandleFunc("PUT /api/menus/{menu}/members/{member}/permissions", s.authenticated(s.saveMemberPermissions))
	mux.HandleFunc("GET /api/menus/{menu}/avatars/{id}", s.authenticated(s.menuAvatar))
	mux.HandleFunc("DELETE /api/menus/{menu}/members/{member}", s.authenticated(s.removeMember))
	mux.HandleFunc("DELETE /api/menus/{menu}/membership", s.authenticated(s.leaveMenu))
	mux.HandleFunc("POST /api/menus/{menu}/invitations", s.authenticated(s.invite))
	mux.HandleFunc("POST /api/menus/{menu}/invitations/revoke", s.authenticated(s.revokeMenuInvitation))
	mux.HandleFunc("GET /api/menus/{menu}", s.authenticated(s.menu))
	mux.HandleFunc("GET /api/menus/{menu}/summary", s.authenticated(s.menuSummary))
	mux.HandleFunc("POST /api/menus/{menu}/dishes", s.authenticated(s.addDish))
	mux.HandleFunc("POST /api/menus/{menu}/dish-cover", s.authenticated(s.generateCover))
	mux.HandleFunc("PATCH /api/menus/{menu}/dishes/{id}", s.authenticated(s.editDish))
	mux.HandleFunc("DELETE /api/menus/{menu}/dishes/{id}", s.authenticated(s.deleteDish))
	mux.HandleFunc("PUT /api/menus/{menu}/meals/{date}/{slot}/{id}", s.authenticated(s.changeMeal(service.AddMeal)))
	mux.HandleFunc("DELETE /api/menus/{menu}/meals/{date}/{slot}/{id}", s.authenticated(s.changeMeal(service.RemoveMeal)))
	mux.HandleFunc("PUT /api/menus/{menu}/orders/{date}/{slot}/{id}", s.authenticated(s.changeDishOrder))
	mux.HandleFunc("DELETE /api/menus/{menu}/orders/{date}/{slot}/{id}", s.authenticated(s.changeDishOrder))
	mux.HandleFunc("GET /api/photos/{id}", s.authenticated(s.photo))
	mux.HandleFunc("GET /api/backups/export", s.authenticated(s.exportBackup))
	mux.HandleFunc("PUT /api/backups/import/{id}", s.authenticated(s.uploadBackup))
	mux.HandleFunc("GET /api/backups/import/{id}", s.authenticated(s.previewBackup))
	mux.HandleFunc("DELETE /api/backups/import/{id}", s.authenticated(s.cancelBackup))
	mux.HandleFunc("POST /api/backups/import/{id}/restore", s.authenticated(s.restoreBackup))
	mux.HandleFunc("GET /api/backups/import/{id}/restore", s.authenticated(s.backupStatus))
	mux.HandleFunc("GET /api/", http.NotFound)
	mux.Handle("GET /", http.FileServerFS(assets))
	protected := http.NewCrossOriginProtection().Handler(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
		} else if r.URL.Path == "/sw.js" {
			w.Header().Set("Cache-Control", "no-store")
		} else if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		protected.ServeHTTP(w, r)
	})
}

func readJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(value); err != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid-form", 400)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}

func writeResult(w http.ResponseWriter, value any, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, value)
}

func writeNoContent(w http.ResponseWriter, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeError(w http.ResponseWriter, err error) {
	var appError service.Error
	if !errors.As(err, &appError) {
		http.Error(w, "unavailable", http.StatusInternalServerError)
		return
	}
	var status int
	switch appError {
	case service.ErrInvalidName, service.ErrInvalidDish, service.ErrInvalidMeal, service.ErrInvalidEmail, service.ErrInvalidBackup, service.ErrInvalidPush:
		status = http.StatusBadRequest
	case service.ErrPushUnavailable:
		status = http.StatusServiceUnavailable
	case service.ErrSignInRequired:
		status = http.StatusUnauthorized
	case service.ErrAdminRequired, service.ErrAdminAccount, service.ErrInvitationRequired:
		status = http.StatusForbidden
	case service.ErrMenuNotFound, service.ErrDishNotFound, service.ErrInvalidLink, service.ErrAccountNotFound, service.ErrBackupNotFound:
		status = http.StatusNotFound
	case service.ErrDishInUse, service.ErrDifferentAccount, service.ErrAlreadyRegistered, service.ErrAlreadyMember, service.ErrBackupOffset:
		status = http.StatusConflict
	case service.ErrMailLimit:
		status = http.StatusTooManyRequests
	case service.ErrDeliveryFailed:
		status = http.StatusBadGateway
	case service.ErrBackupTooLarge:
		status = http.StatusRequestEntityTooLarge
	case service.ErrBackupPhoto:
		status = http.StatusUnprocessableEntity
	default:
		http.Error(w, "unavailable", http.StatusInternalServerError)
		return
	}
	http.Error(w, appError.Error(), status)
}
