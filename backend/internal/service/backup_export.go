package service

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/kyxie/mynu/internal/model"
)

const (
	backupVersion     = 1
	MaxBackupBytes    = 1 << 30
	MaxBackupChunk    = 4 << 20
	maxBackupManifest = 8 << 20
	maxBackupPhoto    = 6 << 20
	maxBackupEntries  = 50000
)

type backupMenu struct {
	Name string `json:"name"`
	model.Menu
}

type backupManifest struct {
	Version int          `json:"version"`
	Menus   []backupMenu `json:"menus"`
}

type BackupExport struct {
	dir      string
	manifest []byte
	photos   []string
}

func (s *Service) PrepareBackup(userID string, menuIDs []string) (*BackupExport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	accessible, err := tx.Menus(userID)
	if err != nil {
		return nil, err
	}
	if len(menuIDs) > 0 {
		selected := make(map[string]bool, len(menuIDs))
		for _, id := range menuIDs {
			selected[id] = true
		}
		accessible = slices.DeleteFunc(accessible, func(menu model.MenuInfo) bool {
			return !selected[menu.ID]
		})
		if len(accessible) != len(selected) {
			return nil, ErrMenuNotFound
		}
	}
	if len(accessible) == 0 {
		return nil, ErrMenuNotFound
	}
	menus := make([]backupMenu, 0, len(accessible))
	for _, menu := range accessible {
		data, err := tx.Menu(menu.ID, menu.Owner, menu.Owner)
		if err != nil {
			return nil, err
		}
		for i := range data.Dishes {
			dish := &data.Dishes[i]
			if dish.Cover == dish.ID {
				if _, err := os.Stat(s.photoPath(dish.Cover)); errors.Is(err, os.ErrNotExist) {
					explicit, err := tx.HasDishDetails(dish.ID)
					if err != nil {
						return nil, err
					}
					if !explicit {
						dish.Cover = ""
					}
				}
			}
		}
		menus = append(menus, backupMenu{Name: menu.Name, Menu: data})
	}
	manifest, err := json.Marshal(backupManifest{Version: backupVersion, Menus: menus})
	if err != nil {
		return nil, err
	}
	if len(manifest) > maxBackupManifest {
		return nil, ErrBackupTooLarge
	}
	dir, err := os.MkdirTemp(s.photoDir, ".export-")
	if err != nil {
		return nil, err
	}
	backup := &BackupExport{dir: dir, manifest: manifest}
	ready := false
	defer func() {
		if !ready {
			backup.Close()
		}
	}()
	seen := map[string]bool{}
	// Leave room for the ZIP entry headers so the archive also fits the upload limit.
	size := int64(len(manifest) + 256)
	for _, menu := range menus {
		for _, id := range backupPhotoIDs(menu.Menu) {
			if id == "" || seen[id] {
				continue
			}
			if !validID(id) {
				return nil, ErrBackupPhoto
			}
			source := s.photoPath(id)
			file, err := os.Lstat(source)
			if err != nil || !file.Mode().IsRegular() {
				return nil, ErrBackupPhoto
			}
			size += file.Size() + 256
			if size > MaxBackupBytes || file.Size() > maxBackupPhoto || len(seen)+2 > maxBackupEntries {
				return nil, ErrBackupTooLarge
			}
			// Photo files are immutable. Pin this version while the menu is locked.
			if err := os.Link(source, filepath.Join(dir, id+".jpg")); err != nil {
				return nil, err
			}
			seen[id] = true
			backup.photos = append(backup.photos, id)
		}
	}
	ready = true
	return backup, nil
}

func (backup *BackupExport) Close() { _ = os.RemoveAll(backup.dir) }

func (backup *BackupExport) Write(w io.Writer) error {
	archive := zip.NewWriter(w)
	manifest, err := archive.CreateHeader(&zip.FileHeader{Name: "manifest.json", Method: zip.Store})
	if err != nil {
		return err
	}
	if _, err := manifest.Write(backup.manifest); err != nil {
		return err
	}
	for _, id := range backup.photos {
		entry, err := archive.CreateHeader(&zip.FileHeader{Name: "photos/" + id + ".jpg", Method: zip.Store})
		if err != nil {
			return err
		}
		file, err := os.Open(filepath.Join(backup.dir, id+".jpg"))
		if err != nil {
			return err
		}
		_, err = io.Copy(entry, file)
		file.Close()
		if err != nil {
			return err
		}
	}
	return archive.Close()
}

func backupPhotoIDs(menu model.Menu) []string {
	var photos []string
	for _, dish := range menu.Dishes {
		photos = append(photos, dish.Cover, dish.SourcePhoto)
		photos = append(photos, dish.NotePhotos...)
	}
	for _, meal := range menu.Meals {
		photos = append(photos, meal.Photo)
	}
	return photos
}
