package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/kyxie/mynu/internal/model"
)

func (s *Service) ChangeDishOrder(ctx context.Context, menuID string, user model.User, meal model.Meal, offset int, remove bool) (model.MenuSnapshot, error) {
	var snapshot model.MenuSnapshot
	if offset < -14*60 || offset > 12*60 || !meal.Valid() {
		return snapshot, ErrInvalidMeal
	}
	today := time.Now().UTC().Add(-time.Duration(offset) * time.Minute).Format(time.DateOnly)
	if meal.Date <= today {
		return snapshot, ErrInvalidMeal
	}

	tx, err := s.db.Begin()
	if err != nil {
		return snapshot, err
	}
	defer tx.Rollback()
	menu, err := tx.MenuAccess(menuID, user.ID)
	if err != nil {
		return snapshot, menuError(err)
	}
	if menu.Owner || !menu.Permissions.ViewCalendar {
		return snapshot, ErrMenuNotFound
	}
	dish, err := tx.Dish(menuID, meal.Dish)
	if errors.Is(err, sql.ErrNoRows) {
		return snapshot, ErrDishNotFound
	}
	if err != nil {
		return snapshot, err
	}

	var created bool
	if remove {
		err = tx.RemoveDishOrder(menuID, user.ID, meal)
	} else {
		created, err = tx.AddDishOrder(menuID, user.ID, meal)
	}
	if err != nil {
		return snapshot, err
	}
	snapshot, err = menuSnapshot(tx.Queries, menu)
	if err != nil {
		return snapshot, err
	}
	if err := tx.Commit(); err != nil {
		return snapshot, err
	}
	if created {
		s.notifyDishOrder(ctx, menu, user.Name, dish.Name, meal)
	}
	return snapshot, nil
}
