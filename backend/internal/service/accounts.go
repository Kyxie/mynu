package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/model"
)

func (s *Service) InitializeAdmin(email, dataDir string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	adminEmail, err := tx.AdminEmail()
	if err == nil {
		if adminEmail != email {
			return errors.New("MYNU_ADMIN_EMAIL differs from the existing administrator")
		}
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	admin, err := auth.CreateAccount(tx.Tx, email, "Administrator", true)
	if err != nil {
		return err
	}
	if err := importMenu(tx, dataDir, admin.ID); err != nil {
		return err
	}
	return tx.Commit()
}

// The first administrator owns the former single menu.
func importMenu(tx db.Tx, dataDir, owner string) error {
	raw, err := os.ReadFile(filepath.Join(dataDir, "menu.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var old model.Menu
	if err := json.Unmarshal(raw, &old); err != nil {
		return err
	}
	menu, err := createMenu(tx.Queries, owner, "")
	if err != nil {
		return err
	}
	for i := len(old.Dishes) - 1; i >= 0; i-- {
		d := old.Dishes[i]
		if !validID(d.ID) {
			return errors.New("invalid legacy dish ID")
		}
		if err := tx.InsertDish(menu.ID, d.ID, d.Name, nil); err != nil {
			return err
		}
	}
	for _, meal := range old.Meals {
		if !meal.Valid() {
			return errors.New("invalid legacy meal")
		}
		if err := tx.AddMeal(menu.ID, meal); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Account(account auth.Account) (model.User, error) {
	avatar, err := s.db.Avatar(account.ID)
	return model.User{Account: account, Avatar: avatar}, err
}

func (s *Service) Preferences(u model.User) (model.Preferences, error) {
	return s.db.Preferences(u.ID)
}

func (s *Service) UpdatePreferences(u model.User, changes model.PreferenceChanges) (model.Preferences, error) {
	return s.db.UpdatePreferences(u.ID, changes)
}

func (s *Service) Accounts(u model.User) ([]model.DirectoryAccount, error) {
	if !u.Admin {
		return nil, ErrAdminRequired
	}
	return s.db.Accounts()
}

func (s *Service) SetAccountBlocked(u model.User, id string, blocked bool) error {
	if !u.Admin {
		return ErrAdminRequired
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	admin, err := tx.IsAdminAccount(id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAccountNotFound
	}
	if err != nil {
		return err
	}
	if admin {
		return ErrAdminRequired
	}
	if err := auth.SetAccountBlocked(tx.Tx, id, blocked); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) UpdateAccount(u model.User, name *string, photo []byte) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return u, err
	}
	defer tx.Rollback()
	u.Name, u.Avatar, err = tx.UpdateProfile(u.ID, name)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrSignInRequired
	}
	if err != nil {
		return u, err
	}
	previous := u.Avatar
	if photo != nil {
		u.Avatar = newID()
		if err := tx.SetAvatar(u.ID, u.Avatar); err != nil {
			return u, err
		}
		if err := s.writePhoto(u.Avatar, photo); err != nil {
			return u, err
		}
	}
	if err := tx.Commit(); err != nil {
		if photo != nil {
			s.removePhoto(u.Avatar)
		}
		return u, err
	}
	if photo != nil && previous != "" {
		s.removePhoto(previous)
	}
	return u, nil
}

func (s *Service) DeleteAccount(u model.User) error {
	if u.Admin {
		return ErrAdminAccount
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	photos, err := tx.AccountPhotos(u.ID)
	if err != nil {
		return err
	}
	if err := tx.DeleteAccount(u.ID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, id := range photos {
		s.removePhoto(id)
	}
	return nil
}
