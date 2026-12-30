package httpapi

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) exportBackup(w http.ResponseWriter, r *http.Request, user model.User) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeError(w, service.ErrInvalidBackup)
		return
	}
	archive, err := s.app.PrepareBackup(user.ID, query["menu"])
	if err != nil {
		writeError(w, err)
		return
	}
	defer archive.Close()
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="mynu-`+time.Now().UTC().Format(time.DateOnly)+`.zip"`)
	if r.Method == http.MethodHead {
		return
	}
	if err := archive.Write(backupResponse{w}); err != nil {
		panic(http.ErrAbortHandler)
	}
}

type backupResponse struct{ http.ResponseWriter }

func (w backupResponse) Write(data []byte) (int, error) {
	_ = http.NewResponseController(w.ResponseWriter).SetWriteDeadline(time.Now().Add(time.Minute))
	return w.ResponseWriter.Write(data)
}

func (s *controller) uploadBackup(w http.ResponseWriter, r *http.Request, user model.User) {
	offset, offsetErr := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	total, totalErr := strconv.ParseInt(r.URL.Query().Get("total"), 10, 64)
	if offsetErr != nil || totalErr != nil {
		writeError(w, service.ErrInvalidBackup)
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, service.MaxBackupChunk))
	if err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			writeError(w, service.ErrBackupTooLarge)
		} else {
			writeError(w, service.ErrInvalidBackup)
		}
		return
	}
	writeNoContent(w, s.app.UploadBackupChunk(user.ID, r.PathValue("id"), offset, total, data))
}

func (s *controller) previewBackup(w http.ResponseWriter, r *http.Request, user model.User) {
	preview, err := s.app.PreviewBackup(user.ID, r.PathValue("id"))
	writeResult(w, preview, err)
}

func (s *controller) cancelBackup(w http.ResponseWriter, r *http.Request, user model.User) {
	writeNoContent(w, s.app.CancelBackupImport(user.ID, r.PathValue("id")))
}

type backupRestores struct {
	mu   sync.Mutex
	jobs map[string]*backupRestore
}

type backupRestore struct {
	id    string
	done  chan struct{}
	menus []model.MenuInfo
	err   error
}

func (s *controller) restoreBackup(w http.ResponseWriter, r *http.Request, user model.User) {
	id := r.PathValue("id")
	s.backups.mu.Lock()
	defer s.backups.mu.Unlock()
	if job := s.backups.jobs[user.ID]; job != nil {
		if job.id == id {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		select {
		case <-job.done:
		default:
			writeError(w, service.ErrBackupOffset)
			return
		}
	}
	job := &backupRestore{id: id, done: make(chan struct{})}
	s.backups.jobs[user.ID] = job
	go func() {
		defer close(job.done)
		job.menus, job.err = s.app.RestoreBackup(user.ID, id)
	}()
	w.WriteHeader(http.StatusAccepted)
}

func (s *controller) backupStatus(w http.ResponseWriter, r *http.Request, user model.User) {
	s.backups.mu.Lock()
	job := s.backups.jobs[user.ID]
	s.backups.mu.Unlock()
	if job == nil || job.id != r.PathValue("id") {
		writeError(w, service.ErrBackupNotFound)
		return
	}
	select {
	case <-job.done:
		writeResult(w, job.menus, job.err)
	default:
		w.WriteHeader(http.StatusAccepted)
	}
}
