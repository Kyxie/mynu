package service

import (
	"database/sql"
	"errors"

	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/model"
)

func menuError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrMenuNotFound
	}
	return err
}

func (s *Service) Menus(userID string) ([]model.MenuInfo, error) {
	return s.db.Menus(userID)
}

func (s *Service) CreateMenu(owner, value string) (model.MenuInfo, error) {
	name, err := Name(value)
	if err != nil {
		return model.MenuInfo{}, err
	}
	return createMenu(s.db.Queries, owner, name)
}

func createMenu(q db.Queries, owner, name string) (model.MenuInfo, error) {
	menu := model.MenuInfo{ID: newID(), Name: name, Owner: true}
	return menu, q.InsertMenu(menu.ID, owner, name)
}

func (s *Service) RenameMenu(id, owner, value string) (model.MenuInfo, error) {
	name, err := Name(value)
	if err != nil {
		return model.MenuInfo{}, err
	}
	if err := s.db.RenameMenu(id, owner, name); err != nil {
		return model.MenuInfo{}, menuError(err)
	}
	return model.MenuInfo{ID: id, Name: name, Owner: true}, nil
}

func (s *Service) CheckMenuOwner(id, userID string) error {
	_, err := s.db.OwnedMenuName(id, userID)
	return menuError(err)
}

func (s *Service) Members(id, userID string) ([]model.Member, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.MenuAccess(id, userID); err != nil {
		return nil, menuError(err)
	}
	return tx.Members(id)
}

func (s *Service) RemoveMember(id, owner, member string) error {
	return s.db.RemoveMember(id, owner, member)
}

func (s *Service) DeleteMenu(id, owner string) (*model.MenuInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.OwnedMenuName(id, owner); err != nil {
		return nil, menuError(err)
	}
	count, err := tx.OwnedMenuCount(owner)
	if err != nil {
		return nil, err
	}
	photos, err := tx.DishPhotos(id)
	if err != nil {
		return nil, err
	}
	if err := tx.DeleteMenu(id); err != nil {
		return nil, err
	}
	var replacement *model.MenuInfo
	if count == 1 {
		menu, err := createMenu(tx.Queries, owner, "")
		if err != nil {
			return nil, err
		}
		replacement = &menu
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	for _, id := range photos {
		s.removePhoto(id)
	}
	return replacement, nil
}

func (s *Service) Menu(id, userID string) (model.Menu, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.Menu{}, err
	}
	defer tx.Rollback()
	owner, err := tx.MenuAccess(id, userID)
	if err != nil {
		return model.Menu{}, menuError(err)
	}
	return tx.Menu(id, owner)
}

type ChangeKind int

const (
	AddDish ChangeKind = iota + 1
	RenameDish
	DeleteDish
	AddMeal
	RemoveMeal
)

type MenuChange struct {
	Kind   ChangeKind
	DishID string
	Name   string
	Photo  []byte
	Meal   model.Meal
}

func (s *Service) ChangeMenu(id, owner string, change MenuChange) (model.Menu, error) {
	// Serialize operations that update both SQLite and the photo directory.
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return model.Menu{}, err
	}
	defer tx.Rollback()
	if _, err := tx.OwnedMenuName(id, owner); err != nil {
		return model.Menu{}, menuError(err)
	}
	dishID := change.DishID
	if change.Kind != AddDish {
		exists, err := tx.DishExists(id, dishID)
		if err != nil {
			return model.Menu{}, err
		}
		if !exists {
			return model.Menu{}, ErrDishNotFound
		}
	}
	meal := change.Meal
	meal.Dish = dishID
	hasMeal := meal.Date != "" || meal.Slot != ""
	if (hasMeal || change.Kind == AddMeal || change.Kind == RemoveMeal) && !meal.Valid() {
		return model.Menu{}, ErrInvalidMeal
	}
	var created bool
	switch change.Kind {
	case AddDish:
		dishID = newID()
		err = tx.InsertDish(id, dishID, change.Name)
		if err == nil && hasMeal {
			meal.Dish = dishID
			err = tx.AddMeal(id, meal)
		}
		if err == nil {
			err = s.writePhoto(dishID, change.Photo)
			created = err == nil
		}
	case RenameDish:
		err = tx.RenameDish(dishID, change.Name)
	case DeleteDish:
		var inUse bool
		inUse, err = tx.DishInUse(id, dishID)
		if err == nil && inUse {
			return model.Menu{}, ErrDishInUse
		}
		if err == nil {
			err = tx.DeleteDish(dishID)
		}
	case AddMeal:
		err = tx.AddMeal(id, meal)
	case RemoveMeal:
		err = tx.RemoveMeal(id, meal)
	default:
		err = errors.New("unknown menu change")
	}
	if err != nil {
		return model.Menu{}, err
	}
	data, err := tx.Menu(id, true)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		if created {
			s.removePhoto(dishID)
		}
		return model.Menu{}, err
	}
	if change.Kind == DeleteDish {
		s.removePhoto(dishID)
	}
	return data, nil
}
