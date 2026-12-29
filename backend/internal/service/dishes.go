package service

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/model"
)

const MaxNotePhotos = 6

func validateDishDetails(details model.DishDetails) (model.DishDetails, error) {
	if !slices.Contains([]string{"", "circle", "flower", "diamond", "scallop", "hexagon", "rounded"}, details.Shape) ||
		!slices.Contains([]string{"", "terracotta", "midnight", "vine", "cherry", "butter", "cobalt"}, details.Plate) ||
		len(details.Tags) > 24 || len(details.Ingredients) > 24 || utf8.RuneCountInString(details.Notes) > 6000 {
		return details, ErrInvalidDish
	}
	for _, list := range [][]string{details.Tags, details.Ingredients} {
		for i, value := range list {
			list[i] = strings.TrimSpace(value)
			if list[i] == "" || utf8.RuneCountInString(list[i]) > 40 {
				return details, ErrInvalidDish
			}
		}
	}
	return details, nil
}

func (c MenuChange) saveDish(tx db.Tx, menuID string, dish model.Dish, writePhoto func(string, []byte) error) ([]string, error) {
	previousNotes := dish.NotePhotos
	var retired []string
	if c.Details != nil {
		details, err := validateDishDetails(*c.Details)
		if err != nil {
			return nil, err
		}
		dish.DishDetails = details
		for i, photo := range dish.NotePhotos {
			if !slices.Contains(previousNotes, photo) || slices.Contains(dish.NotePhotos[:i], photo) {
				return nil, ErrInvalidDish
			}
		}
		for _, photo := range previousNotes {
			if !slices.Contains(dish.NotePhotos, photo) {
				retired = append(retired, photo)
			}
		}
	}
	if len(dish.NotePhotos)+len(c.NotePhotos) > MaxNotePhotos || (c.RemovePhoto && c.Photo != nil) {
		return nil, ErrInvalidDish
	}

	dish.Name = c.Name
	var err error
	if c.Kind == AddDish {
		err = tx.InsertDish(menuID, dish.ID, dish.Name)
	} else {
		err = tx.RenameDish(dish.ID, dish.Name)
	}
	if err != nil {
		return nil, err
	}

	if c.RemovePhoto || c.Photo != nil {
		retired = append(retired, dish.Cover)
		dish.Cover = ""
	}
	if c.Photo != nil {
		dish.Cover = dish.ID
		if c.Kind == EditDish {
			dish.Cover = newID()
		}
		if err := writePhoto(dish.Cover, c.Photo); err != nil {
			return nil, err
		}
	}
	for _, photo := range c.NotePhotos {
		id := newID()
		if err := writePhoto(id, photo); err != nil {
			return nil, err
		}
		dish.NotePhotos = append(dish.NotePhotos, id)
	}
	return retired, tx.SaveDishDetails(dish)
}

func (c MenuChange) saveMealDetails(tx db.Tx, menuID string, meal model.Meal, writePhoto func(string, []byte) error) (string, error) {
	meal, err := tx.MealDetails(menuID, meal)
	if err != nil {
		return "", err
	}
	var replaced string
	if c.RemovePhoto || c.Photo != nil {
		replaced, meal.Photo = meal.Photo, ""
	}
	if c.Eaten != nil {
		meal.Eaten = *c.Eaten
	}
	if c.Photo != nil {
		meal.Eaten = true
		meal.Photo = newID()
		if err := writePhoto(meal.Photo, c.Photo); err != nil {
			return "", err
		}
	}
	return replaced, tx.SaveMealDetails(menuID, meal)
}
