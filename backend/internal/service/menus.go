package service

import (
	"database/sql"
	"errors"
	"time"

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
	owner, err := tx.MenuAccess(id, userID)
	if err != nil {
		return nil, menuError(err)
	}
	members, err := tx.Members(id)
	if err != nil || !owner {
		return members, err
	}
	pending, err := tx.PendingMembers(id, time.Now().Unix())
	return append(members, pending...), err
}

func (s *Service) RemoveMember(id, owner, member string) error {
	return s.db.RemoveMember(id, owner, member)
}

func (s *Service) LeaveMenu(id, userID string) error {
	return s.db.LeaveMenu(id, userID)
}

func (s *Service) DeleteMenu(id, owner string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.OwnedMenuName(id, owner); err != nil {
		return menuError(err)
	}
	photos, err := tx.MenuPhotos(id)
	if err != nil {
		return err
	}
	if err := tx.DeleteMenu(id); err != nil {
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
	EditDish
	DeleteDish
	AddMeal
	RemoveMeal
)

type MenuChange struct {
	Kind        ChangeKind
	DishID      string
	Name        string
	Details     *model.DishDetails
	Photo       []byte
	RemovePhoto bool
	SourcePhoto []byte
	KeepSource  bool
	NotePhotos  [][]byte
	Meal        model.Meal
	Eaten       *bool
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
	var dish model.Dish
	if change.Kind == AddDish {
		dish.ID = newID()
	} else {
		dish, err = tx.Dish(id, change.DishID)
		if errors.Is(err, sql.ErrNoRows) {
			return model.Menu{}, ErrDishNotFound
		}
		if err != nil {
			return model.Menu{}, err
		}
	}
	meal := change.Meal
	meal.Dish = dish.ID
	hasMeal := meal.Date != "" || meal.Slot != ""
	if (hasMeal || change.Kind == AddMeal || change.Kind == RemoveMeal) && !meal.Valid() {
		return model.Menu{}, ErrInvalidMeal
	}
	var created, retired []string
	committed := false
	defer func() {
		photos := created
		if committed {
			photos = retired
		}
		for _, photo := range photos {
			if photo != "" {
				s.removePhoto(photo)
			}
		}
	}()
	writePhoto := func(id string, photo []byte) error {
		if err := s.writePhoto(id, photo); err != nil {
			return err
		}
		created = append(created, id)
		return nil
	}
	switch change.Kind {
	case AddDish, EditDish:
		retired, err = change.saveDish(tx, id, dish, writePhoto)
		if err == nil && change.Kind == AddDish && hasMeal {
			err = tx.AddMeal(id, meal)
		}
	case DeleteDish:
		var inUse bool
		inUse, err = tx.DishInUse(id, dish.ID)
		if err == nil && inUse {
			return model.Menu{}, ErrDishInUse
		}
		if err == nil {
			retired = append(dish.NotePhotos, dish.Cover, dish.SourcePhoto)
			err = tx.DeleteDish(dish.ID)
		}
	case AddMeal:
		err = tx.AddMeal(id, meal)
		if err == nil && (change.Photo != nil || change.Eaten != nil || change.RemovePhoto) {
			var replaced string
			replaced, err = change.saveMealDetails(tx, id, meal, writePhoto)
			retired = append(retired, replaced)
		}
	case RemoveMeal:
		meal, err = tx.MealDetails(id, meal)
		if err == nil {
			retired = append(retired, meal.Photo)
			err = tx.RemoveMeal(id, meal)
		}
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
	committed = err == nil
	return data, err
}
