package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
	s := &store{dataDir: t.TempDir(), photoDir: t.TempDir()}
	handler := s.handler()
	send := func(req *http.Request, status int) []byte {
		t.Helper()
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
	call("GET", "/api/menu", 200)
	send(form(t, "POST", "/api/dishes", "Soup", []byte("invalid")), 400)
	send(form(t, "POST", "/api/dishes", " ", photo.Bytes()), 400)
	body := send(form(t, "POST", "/api/dishes", "Soup", photo.Bytes()), 200)
	var data menu
	if err := json.Unmarshal(body, &data); err != nil || len(data.Dishes) != 1 {
		t.Fatal("missing dish")
	}
	id := data.Dishes[0].ID
	if !bytes.Equal(call("GET", "/api/photos/"+id, 200), photo.Bytes()) {
		t.Fatal("photo mismatch")
	}
	send(form(t, "PATCH", "/api/dishes/"+id, "Tomato soup", nil), 200)
	path := "/api/meals/2026-12-28/lunch/" + id
	call("PUT", "/api/meals/2026-02-29/lunch/"+id, 400)
	call("PUT", "/api/meals/2026-12-28/brunch/"+id, 400)
	call("PUT", path, 200)
	call("PUT", path, 200)
	call("DELETE", "/api/dishes/"+id, 409)
	handler = (&store{dataDir: s.dataDir, photoDir: s.photoDir}).handler()
	if err := json.Unmarshal(call("GET", "/api/menu", 200), &data); err != nil || len(data.Meals) != 1 || data.Dishes[0].Name != "Tomato soup" {
		t.Fatal("incorrect persisted menu")
	}
	call("DELETE", path, 200)
	call("DELETE", "/api/dishes/"+id, 200)
	call("GET", "/api/photos/"+id, 404)
	call("PUT", path, 404)
	send(form(t, "POST", "/api/dishes", "Soup", photo.Bytes(), meal{Date: "bad", Slot: "dinner"}), 400)
	body = send(form(t, "POST", "/api/dishes", "Soup", photo.Bytes(), meal{Date: "2026-12-28", Slot: "dinner"}), 200)
	if err := json.Unmarshal(body, &data); err != nil || len(data.Dishes) != 1 || len(data.Meals) != 1 || data.Meals[0].Dish != data.Dishes[0].ID {
		t.Fatal("dish and meal must be saved together")
	}
}
