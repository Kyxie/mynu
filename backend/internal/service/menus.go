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

func (s *Service) MenuSelection(userID string) (model.MenuSelection, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuSelection{}, err
	}
	defer tx.Rollback()
	menus, err := tx.Menus(userID)
	if err != nil {
		return model.MenuSelection{}, err
	}
	selected, err := tx.SelectedMenu(userID)
	if err != nil {
		return model.MenuSelection{}, err
	}
	result := model.MenuSelection{Menus: menus}
	for _, menu := range menus {
		if menu.ID == selected {
			result.MenuID = &menu.ID
			return result, nil
		}
	}
	if len(menus) > 0 {
		result.MenuID = &menus[0].ID
	}
	return result, nil
}

func (s *Service) SelectMenu(userID, menuID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.MenuAccess(menuID, userID); err != nil {
		return menuError(err)
	}
	if err := tx.SelectMenu(userID, menuID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) CreateMenu(owner, value string) (model.MenuInfo, error) {
	name, err := Name(value)
	if err != nil {
		return model.MenuInfo{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuInfo{}, err
	}
	defer tx.Rollback()
	menu, err := createMenu(tx.Queries, owner, name)
	if err != nil {
		return model.MenuInfo{}, err
	}
	if err := tx.SelectMenu(owner, menu.ID); err != nil {
		return model.MenuInfo{}, err
	}
	return menu, tx.Commit()
}

func createMenu(q db.Queries, owner, name string) (model.MenuInfo, error) {
	menu := model.MenuInfo{
		ID: newID(), Name: name, Owner: true,
		Permissions: model.MenuPermissions{ViewSummary: true, ViewCalendar: true, InviteMembers: true, EditMenu: true},
	}
	return menu, q.InsertMenu(menu.ID, owner, name)
}

func (s *Service) RenameMenu(id, userID, value string) (model.MenuInfo, error) {
	name, err := Name(value)
	if err != nil {
		return model.MenuInfo{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuInfo{}, err
	}
	defer tx.Rollback()
	menu, err := editableMenu(tx.Queries, id, userID)
	if err != nil {
		return model.MenuInfo{}, err
	}
	if err := tx.RenameMenu(id, name); err != nil {
		return model.MenuInfo{}, err
	}
	menu.Name = name
	return menu, tx.Commit()
}

func editableMenu(q db.Queries, id, userID string) (model.MenuInfo, error) {
	menu, err := q.MenuAccess(id, userID)
	if err != nil {
		return menu, menuError(err)
	}
	if !menu.Permissions.EditMenu {
		return menu, ErrMenuNotFound
	}
	return menu, nil
}

func (s *Service) CheckMenuEditor(id, userID string) error {
	_, err := editableMenu(s.db.Queries, id, userID)
	return err
}

func (s *Service) Members(id, userID string) ([]model.Member, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	menu, err := tx.MenuAccess(id, userID)
	if err != nil {
		return nil, menuError(err)
	}
	members, err := tx.Members(id, menu.Owner)
	if err != nil || !menu.Owner {
		return members, err
	}
	pending, err := tx.PendingMembers(id, time.Now().Unix())
	return append(members, pending...), err
}

func (s *Service) SaveMemberPermissions(id, owner, member string, permissions model.MenuPermissions) error {
	return menuError(s.db.SaveMemberPermissions(id, owner, member, permissions))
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

func (s *Service) Menu(id, userID string) (model.MenuSnapshot, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuSnapshot{}, err
	}
	defer tx.Rollback()
	menu, err := tx.MenuAccess(id, userID)
	if err != nil {
		return model.MenuSnapshot{}, menuError(err)
	}
	return menuSnapshot(tx.Queries, menu)
}

func menuSnapshot(q db.Queries, menu model.MenuInfo) (model.MenuSnapshot, error) {
	data, err := q.Menu(menu.ID, menu.Permissions.ViewCalendar, menu.Owner)
	snapshot := model.MenuSnapshot{Menu: data, Permissions: menu.Permissions, Orders: []model.DishOrder{}}
	if err == nil && menu.Permissions.ViewCalendar {
		snapshot.Orders, err = q.DishOrders(menu.ID)
	}
	return snapshot, err
}

func (s *Service) MenuSummary(id, userID string) (model.MenuSummary, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuSummary{}, err
	}
	defer tx.Rollback()
	menu, err := tx.MenuAccess(id, userID)
	if err != nil {
		return model.MenuSummary{}, menuError(err)
	}
	if !menu.Permissions.ViewSummary {
		return model.MenuSummary{}, ErrMenuNotFound
	}
	return tx.MenuSummary(id)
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

func (s *Service) ChangeMenu(id, userID string, change MenuChange) (model.MenuSnapshot, error) {
	// Serialize operations that update both SQLite and the photo directory.
	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return model.MenuSnapshot{}, err
	}
	defer tx.Rollback()
	menu, err := editableMenu(tx.Queries, id, userID)
	if err != nil {
		return model.MenuSnapshot{}, err
	}
	hasMeal := change.Meal.Date != "" || change.Meal.Slot != ""
	if (hasMeal || change.Kind == AddMeal || change.Kind == RemoveMeal) && !menu.Permissions.ViewCalendar {
		return model.MenuSnapshot{}, ErrMenuNotFound
	}
	var dish model.Dish
	if change.Kind == AddDish {
		dish.ID = newID()
	} else {
		dish, err = tx.Dish(id, change.DishID)
		if errors.Is(err, sql.ErrNoRows) {
			return model.MenuSnapshot{}, ErrDishNotFound
		}
		if err != nil {
			return model.MenuSnapshot{}, err
		}
	}
	meal := change.Meal
	meal.Dish = dish.ID
	if (hasMeal || change.Kind == AddMeal || change.Kind == RemoveMeal) && !meal.Valid() {
		return model.MenuSnapshot{}, ErrInvalidMeal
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
			return model.MenuSnapshot{}, ErrDishInUse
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
		return model.MenuSnapshot{}, err
	}
	data, err := menuSnapshot(tx.Queries, menu)
	if err == nil {
		err = tx.Commit()
	}
	committed = err == nil
	return data, err
}
