package service

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kyxie/mynu/internal/model"
)

type BackupPreview struct {
	Menus []BackupMenuPreview `json:"menus"`
}

type BackupMenuPreview struct {
	Name   string `json:"name"`
	Dishes int    `json:"dishes"`
	Meals  int    `json:"meals"`
	Photos int    `json:"photos"`
}

func (s *Service) backupUploadPath(owner, id string) (string, error) {
	if !validID(owner) || !validID(id) {
		return "", ErrBackupNotFound
	}
	return filepath.Join(s.photoDir, ".backup-uploads", owner+"-"+id), nil
}

func (s *Service) UploadBackupChunk(owner, id string, offset, total int64, data []byte) error {
	if total > MaxBackupBytes || len(data) > MaxBackupChunk {
		return ErrBackupTooLarge
	}
	if total <= 0 || offset < 0 || offset >= total || len(data) == 0 || int64(len(data)) > total-offset {
		return ErrInvalidBackup
	}
	path, err := s.backupUploadPath(owner, id)
	if err != nil {
		return err
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	if offset == 0 {
		root := filepath.Dir(path)
		if err := os.MkdirAll(root, 0700); err != nil {
			return err
		}
		entries, err := os.ReadDir(root)
		if err != nil {
			return err
		}
		cutoff := time.Now().Add(-24 * time.Hour)
		for _, entry := range entries {
			name := entry.Name()
			otherUpload := strings.HasPrefix(name, owner+"-") && !strings.HasPrefix(name, filepath.Base(path)+".") && !strings.HasSuffix(name, ".restoring")
			if info, err := entry.Info(); err == nil && (otherUpload || info.ModTime().Before(cutoff)) {
				_ = os.Remove(filepath.Join(root, name))
			}
		}
	}
	if _, err := os.Stat(path + ".zip"); err == nil {
		return ErrBackupOffset
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	flags := os.O_WRONLY | os.O_APPEND
	if offset == 0 {
		flags |= os.O_CREATE
	}
	partial := path + ".partial"
	file, err := os.OpenFile(partial, flags, 0600)
	if errors.Is(err, os.ErrNotExist) {
		return ErrBackupOffset
	}
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Size() != offset {
		return ErrBackupOffset
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Truncate(offset)
		return err
	}
	if offset+int64(len(data)) == total {
		return os.Rename(partial, path+".zip")
	}
	return nil
}

func (s *Service) CancelBackupImport(owner, id string) error {
	path, err := s.backupUploadPath(owner, id)
	if err != nil {
		return err
	}
	s.uploadMu.Lock()
	defer s.uploadMu.Unlock()
	for _, ext := range []string{".partial", ".zip"} {
		if err := os.Remove(path + ext); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func readBackup(archive *zip.ReadCloser) (backupManifest, map[string]*zip.File, error) {
	var manifest backupManifest
	photos := map[string]*zip.File{}
	var index *zip.File
	if len(archive.File) > maxBackupEntries {
		return manifest, nil, ErrBackupTooLarge
	}
	var declared uint64
	for _, entry := range archive.File {
		if !entry.Mode().IsRegular() {
			return manifest, nil, ErrInvalidBackup
		}
		if entry.Name == "manifest.json" {
			if index != nil || entry.UncompressedSize64 > maxBackupManifest {
				return manifest, nil, ErrInvalidBackup
			}
			index = entry
			continue
		}
		name, prefixed := strings.CutPrefix(entry.Name, "photos/")
		id, jpg := strings.CutSuffix(name, ".jpg")
		if !prefixed || !jpg || !validID(id) || photos[id] != nil || entry.UncompressedSize64 == 0 {
			return manifest, nil, ErrInvalidBackup
		}
		if entry.UncompressedSize64 > maxBackupPhoto || declared+entry.UncompressedSize64 > MaxBackupBytes {
			return manifest, nil, ErrBackupTooLarge
		}
		declared += entry.UncompressedSize64
		photos[id] = entry
	}
	if index == nil {
		return manifest, nil, ErrInvalidBackup
	}
	data, err := readBackupEntry(index, maxBackupManifest)
	if err != nil || json.Unmarshal(data, &manifest) != nil || manifest.Version != backupVersion || len(manifest.Menus) == 0 {
		return manifest, nil, ErrInvalidBackup
	}
	var referenced uint64
	for i := range manifest.Menus {
		menu := &manifest.Menus[i]
		if err := validateBackupMenu(menu); err != nil {
			return manifest, nil, err
		}
		for _, id := range backupPhotoIDs(menu.Menu) {
			if id == "" {
				continue
			}
			entry := photos[id]
			if entry == nil {
				return manifest, nil, ErrInvalidBackup
			}
			referenced += entry.UncompressedSize64
			if referenced > MaxBackupBytes {
				return manifest, nil, ErrBackupTooLarge
			}
		}
	}
	return manifest, photos, nil
}

func validateBackupMenu(menu *backupMenu) error {
	if menu.Name != "" {
		name, err := Name(menu.Name)
		if err != nil {
			return ErrInvalidBackup
		}
		menu.Name = name
	}
	dishes := map[string]bool{}
	for i := range menu.Dishes {
		dish := &menu.Dishes[i]
		name, nameErr := Name(dish.Name)
		details, detailsErr := validateDishDetails(dish.DishDetails)
		if nameErr != nil || detailsErr != nil || dishes[dish.ID] || !validID(dish.ID) || len(dish.NotePhotos) > MaxNotePhotos {
			return ErrInvalidBackup
		}
		for _, id := range dish.NotePhotos {
			if !validID(id) {
				return ErrInvalidBackup
			}
		}
		dish.Name, dish.DishDetails = name, details
		dishes[dish.ID] = true
	}
	meals := map[model.Meal]bool{}
	for _, meal := range menu.Meals {
		key := model.Meal{Date: meal.Date, Slot: meal.Slot, Dish: meal.Dish}
		if !dishes[meal.Dish] || !meal.Valid() || meals[key] {
			return ErrInvalidBackup
		}
		meals[key] = true
	}
	return nil
}

func readBackupEntry(entry *zip.File, limit int64) ([]byte, error) {
	file, err := entry.Open()
	if err != nil {
		return nil, ErrInvalidBackup
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || int64(len(data)) > limit || uint64(len(data)) != entry.UncompressedSize64 {
		return nil, ErrInvalidBackup
	}
	return data, nil
}

func openBackup(path string) (*zip.ReadCloser, error) {
	archive, err := zip.OpenReader(path + ".zip")
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrBackupNotFound
	}
	if err != nil {
		if archive != nil {
			archive.Close()
		}
		return nil, ErrInvalidBackup
	}
	return archive, nil
}

func (s *Service) PreviewBackup(owner, id string) (BackupPreview, error) {
	path, err := s.backupUploadPath(owner, id)
	if err != nil {
		return BackupPreview{}, err
	}
	archive, err := openBackup(path)
	if err != nil {
		return BackupPreview{}, err
	}
	defer archive.Close()
	manifest, _, err := readBackup(archive)
	if err != nil {
		return BackupPreview{}, err
	}
	result := BackupPreview{Menus: make([]BackupMenuPreview, 0, len(manifest.Menus))}
	for _, menu := range manifest.Menus {
		photos := map[string]bool{}
		for _, id := range backupPhotoIDs(menu.Menu) {
			if id != "" {
				photos[id] = true
			}
		}
		result.Menus = append(result.Menus, BackupMenuPreview{menu.Name, len(menu.Dishes), len(menu.Meals), len(photos)})
	}
	return result, nil
}

func (s *Service) RestoreBackup(owner, id string) ([]model.MenuInfo, error) {
	path, err := s.backupUploadPath(owner, id)
	if err != nil {
		return nil, err
	}
	s.uploadMu.Lock()
	snapshot, err := openBackup(path)
	if err == nil {
		err = os.Rename(path+".zip", path+".restoring")
	}
	s.uploadMu.Unlock()
	if err != nil {
		if snapshot != nil {
			snapshot.Close()
		}
		return nil, err
	}
	defer snapshot.Close()
	defer os.Remove(path + ".restoring")
	manifest, entries, err := readBackup(snapshot)
	if err != nil {
		return nil, err
	}

	staging, err := os.MkdirTemp(s.photoDir, ".restore-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(staging)
	var staged, published []string
	committed := false
	defer func() {
		if !committed {
			for _, photo := range published {
				s.removePhoto(photo)
			}
		}
	}()
	copyPhoto := func(id *string) error {
		if *id == "" {
			return nil
		}
		data, err := readBackupEntry(entries[*id], maxBackupPhoto)
		if err != nil {
			return err
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 1920 || cfg.Height > 1920 {
			return ErrInvalidBackup
		}
		if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
			return ErrInvalidBackup
		}
		*id = newID()
		if err := writePhotoFile(filepath.Join(staging, *id+".jpg"), data); err != nil {
			return err
		}
		staged = append(staged, *id)
		return nil
	}
	for index := range manifest.Menus {
		saved := &manifest.Menus[index]
		ids := map[string]string{}
		for i := range saved.Dishes {
			dish := &saved.Dishes[i]
			old := dish.ID
			dish.ID = newID()
			ids[old] = dish.ID
			if err := copyPhoto(&dish.Cover); err != nil {
				return nil, err
			}
			if err := copyPhoto(&dish.SourcePhoto); err != nil {
				return nil, err
			}
			for i := range dish.NotePhotos {
				if err := copyPhoto(&dish.NotePhotos[i]); err != nil {
					return nil, err
				}
			}
		}
		for i := range saved.Meals {
			meal := &saved.Meals[i]
			meal.Dish = ids[meal.Dish]
			if err := copyPhoto(&meal.Photo); err != nil {
				return nil, err
			}
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, id := range staged {
		if err := os.Link(filepath.Join(staging, id+".jpg"), s.photoPath(id)); err != nil {
			return nil, err
		}
		published = append(published, id)
	}
	existing, err := tx.Menus(owner)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, menu := range existing {
		names[menu.Name] = true
	}
	imported := make([]model.MenuInfo, 0, len(manifest.Menus))
	for _, saved := range manifest.Menus {
		name := backupMenuName(saved.Name, names)
		menu, err := createMenu(tx.Queries, owner, name)
		if err != nil {
			return nil, err
		}
		names[name] = true
		for i := len(saved.Dishes) - 1; i >= 0; i-- {
			dish := saved.Dishes[i]
			if err := tx.InsertDish(menu.ID, dish.ID, dish.Name, dish.CreatedAt); err != nil {
				return nil, err
			}
			if err := tx.SaveDishDetails(dish); err != nil {
				return nil, err
			}
		}
		for _, meal := range saved.Meals {
			if err := tx.AddMeal(menu.ID, meal); err != nil {
				return nil, err
			}
			if err := tx.SaveMealDetails(menu.ID, meal); err != nil {
				return nil, err
			}
		}
		imported = append(imported, menu)
	}
	selected, err := tx.SelectedMenu(owner)
	if err != nil {
		return nil, err
	}
	if selected == "" {
		first := imported[0].ID
		if len(existing) > 0 {
			first = existing[0].ID
		}
		if err := tx.SelectMenu(owner, first); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	committed = true
	return imported, nil
}

func backupMenuName(name string, used map[string]bool) string {
	if !used[name] {
		return name
	}
	for n := 1; ; n++ {
		suffix := " (imported)"
		if n > 1 {
			suffix = fmt.Sprintf(" (imported %d)", n)
		}
		runes := []rune(name)
		base := string(runes[:min(len(runes), 80-utf8.RuneCountInString(suffix))])
		candidate := strings.TrimSpace(base + suffix)
		if !used[candidate] {
			return candidate
		}
	}
}
