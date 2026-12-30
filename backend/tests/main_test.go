package tests

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/kyxie/mynu"
	"github.com/kyxie/mynu/internal/model"
)

type dish struct {
	ID, Name string
}

func TestDishCreationTimeMigration(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, _, deliver := testStore(t, dataDir, photoDir)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	path := "/api/menus/" + createTestMenu(t, h, admin, "Dinner")
	first := decode[model.Menu](t, send(t, h, form(t, "POST", path+"/dishes", "Soup", nil), admin, 200)).Dishes[0]
	if first.CreatedAt == nil {
		t.Fatal("new dish has no creation time")
	}
	call(t, h, "PUT", path+"/meals/2026-12-29/dinner/"+first.ID, nil, admin, 200)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	conn, err := sql.Open("sqlite", filepath.Join(dataDir, "mynu.db"))
	if err != nil {
		t.Fatal(err)
	}
	_, dropErr := conn.Exec("ALTER TABLE dishes DROP COLUMN created_at")
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if dropErr != nil {
		t.Fatal(dropErr)
	}

	s, _, _ = testStore(t, dataDir, photoDir)
	h = s.Handler()
	data := decode[model.Menu](t, call(t, h, "GET", path, nil, admin, 200))
	if len(data.Dishes) != 1 || data.Dishes[0].CreatedAt != nil || data.Dishes[0].ID != first.ID ||
		len(data.Meals) != 1 || data.Meals[0].Dish != first.ID {
		t.Fatalf("unexpected migrated menu: %+v", data)
	}

	data = decode[model.Menu](t, send(t, h, form(t, "POST", path+"/dishes", "Salad", nil), admin, 200))
	if len(data.Dishes) != 2 || data.Dishes[0].CreatedAt == nil {
		t.Fatalf("creation time missing after upgrade: %+v", data.Dishes)
	}
}

func TestDishDetailsAndMealPhotos(t *testing.T) {
	photos := t.TempDir()
	s, _, deliver := testStore(t, t.TempDir(), photos)
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	prefix := "/api/menus/" + createTestMenu(t, h, admin, "Dinner")
	dishes := prefix + "/dishes"
	post := func(method, path string, fields map[string]string, uploads map[string][]byte, status int) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		for key, value := range fields {
			if err := writer.WriteField(key, value); err != nil {
				t.Fatal(err)
			}
		}
		for key, value := range uploads {
			part, err := writer.CreateFormFile(key, "photo.jpg")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(value); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, &body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		return send(t, h, req, admin, status)
	}
	jpegOfWidth := func(width int) []byte {
		t.Helper()
		var photo bytes.Buffer
		if err := jpeg.Encode(&photo, image.NewRGBA(image.Rect(0, 0, width, 12)), nil); err != nil {
			t.Fatal(err)
		}
		return photo.Bytes()
	}
	details := `{"shape":"flower","plate":"cherry","tags":["Main"],"ingredients":["Tomato"],"notes":"Simmer gently."}`
	fields := map[string]string{"name": "Soup", "details": details}
	created := decode[model.Menu](t, post("POST", dishes, fields, map[string][]byte{"notePhoto": jpegOfWidth(8)}, 200)).Dishes[0]
	if created.Cover != "" || created.Shape != "flower" || created.Plate != "cherry" ||
		created.Notes != "Simmer gently." || len(created.NotePhotos) != 1 || len(created.Tags) != 1 ||
		len(created.Ingredients) != 1 {
		t.Fatalf("incorrect dish: %+v", created)
	}
	call(t, h, "GET", "/api/photos/"+created.NotePhotos[0], nil, admin, 200)
	coverBytes, mealBytes := jpegOfWidth(18), jpegOfWidth(31)
	dishPath := dishes + "/" + created.ID
	firstMeal := prefix + "/meals/2027-01-05/dinner/" + created.ID
	secondMeal := prefix + "/meals/2027-01-06/dinner/" + created.ID
	call(t, h, "PUT", secondMeal, nil, admin, 200)
	data := decode[model.Menu](t, post("PUT", firstMeal, map[string]string{"eaten": "true"}, map[string][]byte{"photo": mealBytes}, 200))
	if len(data.Meals) != 2 || data.Meals[0].Eaten || data.Meals[0].Photo != "" || !data.Meals[1].Eaten || data.Meals[1].Photo == "" {
		t.Fatalf("incorrect separate meal records: %+v", data.Meals)
	}
	mealPhoto := data.Meals[1].Photo
	edited := decode[model.Menu](t, post("PATCH", dishPath, map[string]string{"name": "Tomato soup"}, map[string][]byte{"photo": coverBytes}, 200)).Dishes[0]
	if edited.Cover == "" || edited.Cover == mealPhoto || edited.NotePhotos[0] != created.NotePhotos[0] {
		t.Fatalf("incorrect cover or note photos after edit: %+v", edited)
	}
	if got := call(t, h, "GET", "/api/photos/"+mealPhoto, nil, admin, 200).Body.Bytes(); !bytes.Equal(got, mealBytes) {
		t.Fatal("cover edit changed the meal photo")
	}
	if got := call(t, h, "GET", "/api/photos/"+edited.Cover, nil, admin, 200).Body.Bytes(); !bytes.Equal(got, coverBytes) {
		t.Fatal("cover photo does not match the upload")
	}
	coverDetails := `{"shape":"rounded","plate":"red-dot","generated":true,"crop":{"x":0.3,"y":0,"zoom":2,"aspect":1},"notePhotos":["` + created.NotePhotos[0] + `"]}`
	generated := decode[model.Menu](t, post("PATCH", dishPath, map[string]string{
		"name": "Tomato soup", "keepSource": "1", "details": coverDetails,
	}, map[string][]byte{"photo": jpegOfWidth(24)}, 200)).Dishes[0]
	if generated.Crop == nil || generated.Crop.Zoom != 2 || generated.SourcePhoto != edited.Cover ||
		generated.Cover == edited.Cover || !generated.Generated {
		t.Fatalf("generation or crop did not retain the original photo: %+v", generated)
	}
	if got := call(t, h, "GET", "/api/photos/"+generated.SourcePhoto, nil, admin, 200).Body.Bytes(); !bytes.Equal(got, coverBytes) {
		t.Fatal("original cover changed")
	}
	call(t, h, "POST", prefix+"/dish-cover", nil, admin, 503)
	post("PATCH", dishPath, map[string]string{"name": "Soup", "details": `{"notePhotos":["` + mealPhoto + `"]}`}, nil, 400)
	call(t, h, "DELETE", firstMeal, nil, admin, 200)
	call(t, h, "DELETE", secondMeal, nil, admin, 200)
	call(t, h, "DELETE", dishPath, nil, admin, 200)
	if entries, err := os.ReadDir(photos); err != nil || len(entries) != 0 {
		t.Fatalf("deleted dish and meals left photos: %v (%v)", entries, err)
	}
}

type meal struct {
	Date, Slot, Dish string
}

type menu struct {
	Dishes []dish
	Meals  []meal
}

type menuInfo struct {
	ID, Name string
	Owner    bool
}

type menuMember struct {
	ID, Name, Avatar string
	Pending          bool
}

type user struct {
	ID, Email, Name string
	Admin           bool
	Avatar          string
}

type accessLink struct {
	Email   string
	NewUser bool
}

type pendingMenu struct {
	ID string
}

func form(t *testing.T, method, path, name string, photo []byte, meals ...meal) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	parts := multipart.NewWriter(&buf)
	if err := parts.WriteField("name", name); err != nil {
		t.Fatal(err)
	}
	for _, entry := range meals {
		if parts.WriteField("date", entry.Date) != nil || parts.WriteField("slot", entry.Slot) != nil {
			t.Fatal("could not write meal")
		}
	}
	if photo != nil {
		part, err := parts.CreateFormFile("photo", "dish.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = part.Write(photo); err != nil {
			t.Fatal(err)
		}
	}
	if err := parts.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", parts.FormDataContentType())
	return req
}

func TestMenu(t *testing.T) {
	dataDir, photoDir := t.TempDir(), t.TempDir()
	s, config, deliver := testStore(t, dataDir, photoDir)
	handler := s.Handler()
	admin := login(t, handler, deliver, adminEmail)
	prefix := "/api/menus/" + createTestMenu(t, handler, admin, "My menu")

	send := func(req *http.Request, status int) []byte {
		t.Helper()
		req.AddCookie(admin)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: got %d, want %d", req.Method, req.URL.Path, res.Code, status)
		}
		return res.Body.Bytes()
	}
	call := func(method, path string, code int) []byte {
		t.Helper()
		return send(httptest.NewRequest(method, path, nil), code)
	}
	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	call("GET", prefix, 200)
	send(form(t, "POST", prefix+"/dishes", "Soup", []byte("invalid")), 400)
	send(form(t, "POST", prefix+"/dishes", " ", photo.Bytes()), 400)
	body := send(form(t, "POST", prefix+"/dishes", "Soup", photo.Bytes()), 200)
	var data menu
	if err := json.Unmarshal(body, &data); err != nil || len(data.Dishes) != 1 {
		t.Fatal("missing dish")
	}
	id := data.Dishes[0].ID
	if !bytes.Equal(call("GET", "/api/photos/"+id, 200), photo.Bytes()) {
		t.Fatal("photo mismatch")
	}
	send(form(t, "PATCH", prefix+"/dishes/"+id, "Tomato soup", nil), 200)
	path := prefix + "/meals/2026-12-28/lunch/" + id
	call("PUT", prefix+"/meals/2026-02-29/lunch/"+id, 400)
	call("PUT", prefix+"/meals/2026-12-28/brunch/"+id, 400)
	call("PUT", path, 200)
	call("PUT", path, 200)
	call("DELETE", prefix+"/dishes/"+id, 409)
	s.Close()
	reopened, err := mynu.Open(dataDir, photoDir, config)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	handler = reopened.Handler()
	if err := json.Unmarshal(call("GET", prefix, 200), &data); err != nil || len(data.Meals) != 1 || data.Dishes[0].Name != "Tomato soup" {
		t.Fatal("incorrect persisted menu")
	}
	call("DELETE", path, 200)
	call("DELETE", prefix+"/dishes/"+id, 200)
	call("GET", "/api/photos/"+id, 404)
	call("PUT", path, 404)
	send(form(t, "POST", prefix+"/dishes", "Soup", photo.Bytes(), meal{Date: "bad", Slot: "dinner"}), 400)
	body = send(form(t, "POST", prefix+"/dishes", "Soup", photo.Bytes(), meal{Date: "2026-12-28", Slot: "dinner"}), 200)
	if err := json.Unmarshal(body, &data); err != nil || len(data.Dishes) != 1 || len(data.Meals) != 1 || data.Meals[0].Dish != data.Dishes[0].ID {
		t.Fatal("dish and meal must be saved together")
	}
}
