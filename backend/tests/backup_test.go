package tests

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/kyxie/mynu/auth"
	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func TestPortableBackupRoundTrip(t *testing.T) {
	s, _, deliver := testStore(t, t.TempDir(), t.TempDir())
	h := s.Handler()
	admin := login(t, h, deliver, adminEmail)
	menuID := createTestMenu(t, h, admin, "Dinner")
	privateID := createTestMenu(t, h, admin, "Private lunch")
	menuPath := "/api/menus/" + menuID
	call(t, h, "POST", menuPath+"/invitations", map[string]string{"email": guestEmail}, admin, 204)
	register(t, h, mailedToken(t, deliver, guestEmail), "Guest")
	guest := login(t, h, deliver, guestEmail)

	var photo bytes.Buffer
	if err := jpeg.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	uploadPhotos := func(method, path string, fields map[string]string, photos ...string) model.Menu {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		for field, value := range fields {
			if err := form.WriteField(field, value); err != nil {
				t.Fatal(err)
			}
		}
		for _, field := range photos {
			part, err := form.CreateFormFile(field, "photo.jpg")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(photo.Bytes()); err != nil {
				t.Fatal(err)
			}
		}
		if err := form.Close(); err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(method, path, &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		return decode[model.Menu](t, send(t, h, req, admin, http.StatusOK))
	}
	original := uploadPhotos("POST", menuPath+"/dishes", map[string]string{
		"name": "Soup", "details": `{"notes":"Serve warm","generated":true,"crop":{"x":0,"y":0,"zoom":2,"aspect":1}}`,
	}, "photo", "sourcePhoto", "notePhoto").Dishes[0]
	mealPhoto := uploadPhotos("PUT", menuPath+"/meals/2026-12-28/dinner/"+original.ID, nil, "photo").Meals[0].Photo

	const exportPath = "/api/backups/export"
	call(t, h, "GET", exportPath, nil, nil, 401)
	call(t, h, "GET", exportPath+"?menu=%", nil, admin, 400)
	call(t, h, "GET", exportPath+"?menu=", nil, admin, 404)
	call(t, h, "HEAD", exportPath+"?menu="+privateID, nil, guest, 404)
	call(t, h, "GET", exportPath+"?menu="+menuID+"&menu="+privateID, nil, guest, 404)
	stage := func(data []byte, session *http.Cookie) string {
		t.Helper()
		path := "/api/backups/import/" + auth.NewToken(16)
		mid := len(data) / 2
		for _, span := range [][2]int{{0, mid}, {mid, len(data)}} {
			url := fmt.Sprintf("%s?offset=%d&total=%d", path, span[0], len(data))
			send(t, h, httptest.NewRequest("PUT", url, bytes.NewReader(data[span[0]:span[1]])), session, 204)
		}
		return path
	}
	createTestMenu(t, h, guest, "Guest private menu")
	sharedExport := exportPath + "?menu=" + menuID
	call(t, h, "HEAD", sharedExport, nil, guest, 200)
	sharedZIP := call(t, h, "GET", sharedExport, nil, guest, 200).Body.Bytes()
	sharedArchive, err := zip.NewReader(bytes.NewReader(sharedZIP), int64(len(sharedZIP)))
	if err != nil {
		t.Fatal(err)
	}
	var sharedFiles []string
	for _, file := range sharedArchive.File {
		sharedFiles = append(sharedFiles, file.Name)
	}
	for _, id := range []string{original.SourcePhoto, mealPhoto} {
		if slices.Contains(sharedFiles, "photos/"+id+".jpg") {
			t.Fatalf("member backup contains a private photo: %s", id)
		}
	}
	guestPath := stage(sharedZIP, guest)
	sharedPreview := decode[service.BackupPreview](t, call(t, h, "GET", guestPath, nil, guest, 200))
	wantShared := service.BackupMenuPreview{Name: "Dinner", Dishes: 1, Photos: 2}
	if !slices.Equal(sharedPreview.Menus, []service.BackupMenuPreview{wantShared}) {
		t.Fatalf("member backup must contain only accessible data: %+v", sharedPreview)
	}
	privateZIP := call(t, h, "GET", exportPath+"?menu="+privateID, nil, admin, 200).Body.Bytes()
	privateArchive, err := zip.NewReader(bytes.NewReader(privateZIP), int64(len(privateZIP)))
	if err != nil {
		t.Fatal(err)
	}
	if len(privateArchive.File) != 1 || privateArchive.File[0].Name != "manifest.json" {
		t.Fatal("export of an empty menu contains files from another menu")
	}
	privatePath := stage(privateZIP, admin)
	privatePreview := decode[service.BackupPreview](t, call(t, h, "GET", privatePath, nil, admin, 200))
	if !slices.Equal(privatePreview.Menus, []service.BackupMenuPreview{{Name: "Private lunch"}}) {
		t.Fatalf("unexpected selected menu: %+v", privatePreview)
	}

	encoded := call(t, h, "GET", exportPath, nil, admin, 200).Body.Bytes()
	multiExport := exportPath + "?menu=" + privateID + "&menu=" + menuID + "&menu=" + menuID
	if got := call(t, h, "GET", multiExport, nil, admin, 200).Body.Bytes(); !bytes.Equal(got, encoded) {
		t.Fatal("selecting both menus should export each menu once")
	}
	path := stage(encoded, admin)
	call(t, h, "GET", path, nil, guest, 404)
	preview := decode[service.BackupPreview](t, call(t, h, "GET", path, nil, admin, 200))
	wantPreview := service.BackupMenuPreview{Name: "Dinner", Dishes: 1, Meals: 1, Photos: 4}
	if !slices.Equal(preview.Menus, []service.BackupMenuPreview{wantPreview, {Name: "Private lunch"}}) {
		t.Fatalf("unexpected backup preview: %+v", preview)
	}

	restorePath := path + "/restore"
	call(t, h, "POST", restorePath, nil, admin, 202)
	deadline := time.Now().Add(5 * time.Second)
	var imported []model.MenuInfo
	for time.Now().Before(deadline) {
		req := httptest.NewRequest("GET", restorePath, nil)
		req.AddCookie(admin)
		result := httptest.NewRecorder()
		h.ServeHTTP(result, req)
		if result.Code == http.StatusAccepted {
			time.Sleep(time.Millisecond)
			continue
		}
		if result.Code != http.StatusOK || json.Unmarshal(result.Body.Bytes(), &imported) != nil {
			t.Fatalf("restore failed: %d %s", result.Code, result.Body.String())
		}
		break
	}
	if len(imported) != 2 || imported[0].ID == menuID || !imported[0].Owner || imported[0].Name == "Dinner" {
		t.Fatalf("expected two new owned menus: %+v", imported)
	}
	selection := decode[model.MenuSelection](t, call(t, h, "GET", "/api/menus/current", nil, admin, 200))
	if selection.MenuID == nil || *selection.MenuID != privateID {
		t.Fatal("restoring menus changed the current menu")
	}
	newPath := "/api/menus/" + imported[0].ID
	call(t, h, "GET", newPath, nil, guest, 404)
	data := decode[model.Menu](t, call(t, h, "GET", newPath, nil, admin, 200))
	dish := data.Dishes[0]
	meal := data.Meals[0]
	if dish.ID == original.ID || dish.Cover == original.Cover || dish.Notes != original.Notes || dish.Crop == nil || *dish.Crop != *original.Crop ||
		!dish.Generated || meal.Dish != dish.ID || !meal.Eaten || meal.Date != "2026-12-28" {
		t.Fatalf("incorrect restored content: %+v", data)
	}
	for _, id := range []string{dish.Cover, dish.SourcePhoto, dish.NotePhotos[0], meal.Photo} {
		if got := call(t, h, "GET", "/api/photos/"+id, nil, admin, 200).Body.Bytes(); !bytes.Equal(got, photo.Bytes()) {
			t.Fatal("restored photo differs from the original JPEG")
		}
	}
	call(t, h, "POST", restorePath, nil, admin, 202)
	menus := decode[[]model.MenuInfo](t, call(t, h, "GET", "/api/menus", nil, admin, 200))
	if len(menus) != 4 {
		t.Fatalf("restore retry created duplicate menus: %+v", menus)
	}
}
