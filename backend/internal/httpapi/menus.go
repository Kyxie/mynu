package httpapi

import (
	"encoding/json"
	"mime"
	"net/http"
	"strconv"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) menuList(w http.ResponseWriter, _ *http.Request, u model.User) {
	menus, err := s.app.Menus(u.ID)
	writeResult(w, menus, err)
}

func (s *controller) menuSelection(w http.ResponseWriter, _ *http.Request, u model.User) {
	selection, err := s.app.MenuSelection(u.ID)
	writeResult(w, selection, err)
}

func (s *controller) selectMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	var input struct {
		MenuID string `json:"menuId"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.MenuID == "" {
		http.Error(w, "invalid-form", http.StatusBadRequest)
		return
	}
	writeNoContent(w, s.app.SelectMenu(u.ID, input.MenuID))
}

func (s *controller) createMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}
	menu, err := s.app.CreateMenu(u.ID, input.Name)
	writeResult(w, menu, err)
}

func (s *controller) renameMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	var input struct{ Name string }
	if !readJSON(w, r, &input) {
		return
	}
	menu, err := s.app.RenameMenu(r.PathValue("menu"), u.ID, input.Name)
	writeResult(w, menu, err)
}

func (s *controller) deleteMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	writeResult(w, nil, s.app.DeleteMenu(r.PathValue("menu"), u.ID))
}

func (s *controller) menuMembers(w http.ResponseWriter, r *http.Request, u model.User) {
	members, err := s.app.Members(r.PathValue("menu"), u.ID)
	writeResult(w, members, err)
}

func (s *controller) saveMemberPermissions(w http.ResponseWriter, r *http.Request, u model.User) {
	var input struct {
		ViewSummary   *bool `json:"viewSummary"`
		ViewCalendar  *bool `json:"viewCalendar"`
		InviteMembers *bool `json:"inviteMembers"`
		EditMenu      *bool `json:"editMenu"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.ViewSummary == nil || input.ViewCalendar == nil || input.InviteMembers == nil || input.EditMenu == nil {
		http.Error(w, "invalid-form", http.StatusBadRequest)
		return
	}
	writeNoContent(w, s.app.SaveMemberPermissions(r.PathValue("menu"), u.ID, r.PathValue("member"), model.MenuPermissions{
		ViewSummary: *input.ViewSummary, ViewCalendar: *input.ViewCalendar,
		InviteMembers: *input.InviteMembers, EditMenu: *input.EditMenu,
	}))
}

func (s *controller) removeMember(w http.ResponseWriter, r *http.Request, u model.User) {
	writeNoContent(w, s.app.RemoveMember(r.PathValue("menu"), u.ID, r.PathValue("member")))
}

func (s *controller) leaveMenu(w http.ResponseWriter, r *http.Request, u model.User) {
	writeNoContent(w, s.app.LeaveMenu(r.PathValue("menu"), u.ID))
}

func (s *controller) menu(w http.ResponseWriter, r *http.Request, u model.User) {
	menu, err := s.app.Menu(r.PathValue("menu"), u.ID)
	writeResult(w, menu, err)
}

func (s *controller) menuSummary(w http.ResponseWriter, r *http.Request, u model.User) {
	data, err := s.app.MenuSummary(r.PathValue("menu"), u.ID)
	writeResult(w, data, err)
}

func (s *controller) addDish(w http.ResponseWriter, r *http.Request, u model.User) {
	s.saveDish(w, r, u, service.AddDish)
}

func (s *controller) editDish(w http.ResponseWriter, r *http.Request, u model.User) {
	s.saveDish(w, r, u, service.EditDish)
}

func (s *controller) saveDish(w http.ResponseWriter, r *http.Request, u model.User, kind service.ChangeKind) {
	menuID := r.PathValue("menu")
	if err := s.app.CheckMenuEditor(menuID, u.ID); err != nil {
		writeError(w, err)
		return
	}
	if !readPhotoForm(w, r) {
		return
	}
	defer r.MultipartForm.RemoveAll()
	name, err := service.Name(r.PostFormValue("name"))
	if err != nil {
		writeError(w, err)
		return
	}
	change := service.MenuChange{Kind: kind, DishID: r.PathValue("id"), Name: name}
	if raw := r.PostFormValue("details"); raw != "" {
		var details model.DishDetails
		if err := json.Unmarshal([]byte(raw), &details); err != nil {
			writeError(w, service.ErrInvalidDish)
			return
		}
		change.Details = &details
	}
	var ok bool
	change.Photo, ok = optionalJPEG(w, r, "photo")
	if !ok {
		return
	}
	change.RemovePhoto = r.PostFormValue("removePhoto") == "1"
	change.SourcePhoto, ok = optionalJPEG(w, r, "sourcePhoto")
	if !ok {
		return
	}
	change.KeepSource = r.PostFormValue("keepSource") == "1"
	notes := r.MultipartForm.File["notePhoto"]
	if len(notes) > service.MaxNotePhotos {
		writeError(w, service.ErrInvalidDish)
		return
	}
	for _, note := range notes {
		file, err := note.Open()
		if err != nil {
			http.Error(w, "invalid-photo", 400)
			return
		}
		photo, ok := readJPEG(w, file, 1920)
		file.Close()
		if !ok {
			return
		}
		change.NotePhotos = append(change.NotePhotos, photo)
	}
	if kind == service.AddDish {
		change.Meal = model.Meal{Date: r.PostFormValue("date"), Slot: r.PostFormValue("slot")}
	}
	menu, err := s.app.ChangeMenu(menuID, u.ID, change)
	writeResult(w, menu, err)
}

func (s *controller) deleteDish(w http.ResponseWriter, r *http.Request, u model.User) {
	menu, err := s.app.ChangeMenu(r.PathValue("menu"), u.ID, service.MenuChange{
		Kind: service.DeleteDish, DishID: r.PathValue("id"),
	})
	writeResult(w, menu, err)
}

func (s *controller) changeMeal(kind service.ChangeKind) func(http.ResponseWriter, *http.Request, model.User) {
	return func(w http.ResponseWriter, r *http.Request, u model.User) {
		menuID := r.PathValue("menu")
		change := service.MenuChange{
			Kind: kind, DishID: r.PathValue("id"),
			Meal: model.Meal{Date: r.PathValue("date"), Slot: r.PathValue("slot")},
		}
		contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if kind == service.AddMeal && contentType == "multipart/form-data" {
			if err := s.app.CheckMenuEditor(menuID, u.ID); err != nil {
				writeError(w, err)
				return
			}
			if !readPhotoForm(w, r) {
				return
			}
			defer r.MultipartForm.RemoveAll()
			var ok bool
			change.Photo, ok = optionalJPEG(w, r, "photo")
			if !ok {
				return
			}
			change.RemovePhoto = r.PostFormValue("removePhoto") == "1"
			if input := r.PostFormValue("eaten"); input != "" {
				eaten, err := strconv.ParseBool(input)
				if err != nil {
					writeError(w, service.ErrInvalidMeal)
					return
				}
				change.Eaten = &eaten
			}
		}
		menu, err := s.app.ChangeMenu(menuID, u.ID, change)
		writeResult(w, menu, err)
	}
}

func (s *controller) changeDishOrder(w http.ResponseWriter, r *http.Request, user model.User) {
	var input struct {
		OffsetMinutes int `json:"offsetMinutes"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	meal := model.Meal{Date: r.PathValue("date"), Slot: r.PathValue("slot"), Dish: r.PathValue("id")}
	menu, err := s.app.ChangeDishOrder(r.Context(), r.PathValue("menu"), user, meal, input.OffsetMinutes, r.Method == http.MethodDelete)
	writeResult(w, menu, err)
}
