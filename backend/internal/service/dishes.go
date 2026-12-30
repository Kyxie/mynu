package service

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kyxie/mynu/internal/db"
	"github.com/kyxie/mynu/internal/model"
)

const MaxNotePhotos = 6

var plateNames = map[string]string{
	"terracotta":         "ivory ceramic with warm terracotta dots around the rim",
	"blue-petal":         "ivory and pale blue ceramic with radially outlined petals",
	"red-dot":            "ivory ceramic with broad hand-painted wine-red polka dots",
	"navy-stripe":        "ivory porcelain with dense narrow navy radial stripes",
	"orange-flower":      "ivory eight-lobed ceramic with burnt-orange blossom and olive accents",
	"midnight":           "midnight-blue stoneware with fine tan speckles",
	"vine":               "ivory porcelain rimmed with delicate green vines",
	"cherry":             "blush stoneware rimmed with red cherries and tulips",
	"butter":             "buttercream pottery with ochre and sage speckles",
	"cobalt":             "cobalt-lined fluted ivory porcelain",
	"indigo-splatter":    "blush-beige stoneware with dense indigo glaze splatters at the rim",
	"yellow-wildflowers": "ivory porcelain with two delicate sprays of yellow wildflowers",
	"amber-glaze":        "shallow round ceramic with a mottled warm amber glaze",
	"gold-gingham":       "ivory ceramic brushed with a golden yellow gingham grid",
	"red-loop-scallop":   "ivory scalloped ceramic with fine red loops tracing the rim",
	"pink-heart":         "heart-shaped pale pink ceramic with a softly highlighted rim",
	"ivory-fluted":       "fluted ivory ceramic with a daisy rim and toasted-gold edging",
	"wood-grain":         "a round honey-toned wooden plate with prominent natural grain",
	"silver-beaded":      "a shallow vintage silver plate with a finely beaded rim",
	"pink-blossom":       "a blossom-shaped pale pink ceramic dish with rounded petals",
	"handled-stoneware":  "rustic amber stoneware with two small handles and an ivory well",
	"blue-oval":          "a wide oval ivory platter with broad cobalt strokes on the rim",
	"red-ribbon":         "ivory ceramic with looping red ribbons and bows at the rim",
	"blue-olive":         "ivory ceramic with pale blue rim scallops and an olive green ring",
	"blue-checker":       "square ivory ceramic with a hand-painted blue checkerboard rim",
	"confetti-scallop":   "ivory scalloped ceramic with sparse pastel confetti dots",
}

func validateDishDetails(details model.DishDetails) (model.DishDetails, error) {
	if !slices.Contains([]string{"", "circle", "flower", "diamond", "scallop", "hexagon", "rounded"}, details.Shape) ||
		(details.Plate != "" && plateNames[details.Plate] == "") ||
		len(details.Tags) > 24 || len(details.Ingredients) > 24 || utf8.RuneCountInString(details.Notes) > 6000 {
		return details, ErrInvalidDish
	}
	if crop := details.Crop; crop != nil {
		if crop.Zoom < 1 || crop.Zoom > 8 || crop.Aspect < 1.0/1920 || crop.Aspect > 1920 ||
			math.Abs(crop.X) > (math.Max(1, crop.Aspect)*crop.Zoom-1)/2+0.001 ||
			math.Abs(crop.Y) > (math.Max(1, 1/crop.Aspect)*crop.Zoom-1)/2+0.001 {
			return details, ErrInvalidDish
		}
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
	previousCover, previousSource, previousGenerated := dish.Cover, dish.SourcePhoto, dish.Generated
	generateCover := c.Details != nil && c.Details.Generated && c.Photo != nil
	var retired []string
	if c.Details != nil {
		details, err := validateDishDetails(*c.Details)
		if err != nil {
			return nil, err
		}
		dish.DishDetails = details
		dish.SourcePhoto, dish.Generated = previousSource, previousGenerated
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
		createdAt := time.Now().Unix()
		err = tx.InsertDish(menuID, dish.ID, dish.Name, &createdAt)
	} else {
		err = tx.RenameDish(dish.ID, dish.Name)
	}
	if err != nil {
		return nil, err
	}

	if c.RemovePhoto {
		dish.Cover, dish.SourcePhoto, dish.Generated, dish.Crop = "", "", false, nil
	}
	if c.Photo != nil {
		dish.Cover = dish.ID
		if c.Kind == EditDish {
			dish.Cover = newID()
		}
		if err := writePhoto(dish.Cover, c.Photo); err != nil {
			return nil, err
		}
		dish.Generated = generateCover
		dish.SourcePhoto = ""
		if generateCover {
			if c.SourcePhoto != nil {
				dish.SourcePhoto = newID()
				if err := writePhoto(dish.SourcePhoto, c.SourcePhoto); err != nil {
					return nil, err
				}
			} else if c.KeepSource {
				dish.SourcePhoto = previousSource
				if !previousGenerated {
					dish.SourcePhoto = previousCover
				}
			}
		}
		if c.Details == nil {
			dish.Crop = nil
		}
	}
	for _, photo := range []string{previousCover, previousSource} {
		if photo != "" && photo != dish.Cover && photo != dish.SourcePhoto {
			retired = append(retired, photo)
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
