package httpapi

import (
	"net/http"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func (s *controller) menuList(w http.ResponseWriter, _ *http.Request, u model.User) {
	menus, err := s.app.Menus(u.ID)
	writeResult(w, menus, err)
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

func (s *controller) addDish(w http.ResponseWriter, r *http.Request, u model.User) {
	s.saveDish(w, r, u, service.AddDish)
}

func (s *controller) renameDish(w http.ResponseWriter, r *http.Request, u model.User) {
	s.saveDish(w, r, u, service.RenameDish)
}

func (s *controller) saveDish(w http.ResponseWriter, r *http.Request, u model.User, kind service.ChangeKind) {
	menuID := r.PathValue("menu")
	if err := s.app.CheckMenuOwner(menuID, u.ID); err != nil {
		writeError(w, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		http.Error(w, "invalid-form", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	name, err := service.Name(r.PostFormValue("name"))
	if err != nil {
		writeError(w, err)
		return
	}
	change := service.MenuChange{Kind: kind, DishID: r.PathValue("id"), Name: name}
	if kind == service.AddDish {
		f, _, err := r.FormFile("photo")
		if err != nil {
			http.Error(w, "photo-required", 400)
			return
		}
		defer f.Close()
		photo, ok := readJPEG(w, f, 1920)
		if !ok {
			return
		}
		change.Photo = photo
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
		menu, err := s.app.ChangeMenu(r.PathValue("menu"), u.ID, service.MenuChange{
			Kind: kind, DishID: r.PathValue("id"),
			Meal: model.Meal{Date: r.PathValue("date"), Slot: r.PathValue("slot")},
		})
		writeResult(w, menu, err)
	}
}
