package service

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/kyxie/mynu/internal/model"
)

func (s *Service) photoPath(id string) string {
	return filepath.Join(s.photoDir, id+".jpg")
}

func (s *Service) writePhoto(id string, data []byte) error {
	return writePhotoFile(s.photoPath(id), data)
}

func writePhotoFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			log.Print("Could not remove photo")
		}
	}
	return err
}

func (s *Service) removePhoto(id string) {
	if err := os.Remove(s.photoPath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Print("Could not remove photo")
	}
}

func (s *Service) DishPhoto(id, userID string) (string, error) {
	if !validID(id) {
		return "", ErrPhotoNotFound
	}
	visible, err := s.db.PhotoVisible(id, userID)
	if err != nil {
		return "", err
	}
	if !visible {
		return "", ErrPhotoNotFound
	}
	return s.photoPath(id), nil
}

func (s *Service) AvatarPhoto(id, avatar string) (string, error) {
	if avatar == "" || id != avatar {
		return "", ErrPhotoNotFound
	}
	return s.photoPath(avatar), nil
}

func (s *Service) AdminAvatarPhoto(id string, viewer model.User) (string, error) {
	if !viewer.Admin {
		return "", ErrAdminRequired
	}
	if !validID(id) {
		return "", ErrPhotoNotFound
	}
	exists, err := s.db.AvatarExists(id)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", ErrPhotoNotFound
	}
	return s.photoPath(id), nil
}

func (s *Service) MenuAvatarPhoto(menuID, id, viewerID string) (string, error) {
	if !validID(id) {
		return "", ErrPhotoNotFound
	}
	visible, err := s.db.MenuAvatarVisible(menuID, id, viewerID)
	if err != nil {
		return "", err
	}
	if !visible {
		return "", ErrPhotoNotFound
	}
	return s.photoPath(id), nil
}
