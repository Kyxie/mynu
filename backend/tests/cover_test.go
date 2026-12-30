package tests

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kyxie/mynu/internal/model"
	"github.com/kyxie/mynu/internal/service"
)

func TestCoverGenerationWithAndWithoutReferences(t *testing.T) {
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, image.NewRGBA(image.Rect(0, 0, 12, 12)), nil); err != nil {
		t.Fatal(err)
	}
	dish, plate := jpegBytes.Bytes(), []byte("plate reference")
	payload := base64.StdEncoding.EncodeToString(dish)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" || r.Method != http.MethodPost {
			t.Error("unexpected provider authorization or method")
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/v1/images/generations":
			var fields map[string]string
			if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
				t.Errorf("invalid text-only request: %v", err)
			}
			if fields["model"] != "test-model" || fields["output_format"] != "jpeg" ||
				!strings.Contains(fields["prompt"], "Tomato") || strings.Contains(fields["prompt"], "first image") ||
				fields["image"] != "" {
				t.Error("wrong text-only generation payload")
			}
		case "/v1/images/edits":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("invalid reference request: %v", err)
				w.WriteHeader(400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			if r.FormValue("model") != "test-model" || !strings.Contains(r.FormValue("prompt"), "first image") {
				t.Error("missing model or reference instructions")
			}
			images := r.MultipartForm.File["image[]"]
			if len(images) != 2 {
				t.Errorf("expected two reference images, got %d", len(images))
				break
			}
			for i, expected := range [][]byte{dish, plate} {
				file, err := images[i].Open()
				if err != nil {
					t.Errorf("open reference %d: %v", i, err)
					continue
				}
				data, err := io.ReadAll(file)
				file.Close()
				if err != nil || !bytes.Equal(data, expected) {
					t.Errorf("incorrect reference %d: %v", i, err)
				}
			}
		default:
			t.Errorf("unexpected provider endpoint %s", r.URL.Path)
			w.WriteHeader(404)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"b64_json": payload}}})
	}))
	defer provider.Close()
	generator, err := service.NewCoverGenerator("", provider.URL+"/v1", "test-key", "test-model")
	if err != nil {
		t.Fatal(err)
	}
	details := model.DishDetails{
		Plate: "navy-stripe", Shape: "rounded", Ingredients: []string{"Tomato"}, Notes: "Simmer gently",
	}
	for _, reference := range [][]byte{nil, dish} {
		prompt, selected, err := service.CoverPrompt("Soup", details, reference != nil)
		if err != nil || selected != "navy-stripe" || !strings.Contains(prompt, "rounded square") ||
			!strings.Contains(prompt, "Simmer gently") || !strings.Contains(prompt, "wax-crayon") {
			t.Fatalf("wrong cover prompt: %v", err)
		}
		result, err := generator.Generate(context.Background(), prompt, reference, plate)
		if err != nil || !bytes.Equal(result, dish) {
			t.Fatalf("invalid generated JPEG: %v", err)
		}
	}
}

func TestCoverGenerationDistinguishesQuotaFromRateLimits(t *testing.T) {
	for _, check := range []struct {
		code string
		want string
	}{
		{"credit_balance_exhausted", "cover-quota-exhausted"},
		{"rate_limit_exceeded", "image provider returned HTTP 429"},
	} {
		t.Run(check.code, func(t *testing.T) {
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{
					"code": check.code, "message": "Private provider diagnostic",
				}})
			}))
			defer provider.Close()
			generator, err := service.NewCoverGenerator("", provider.URL+"/v1", "test-key", "test-model")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := generator.Generate(context.Background(), "Test cover", nil, nil); err == nil || err.Error() != check.want {
				t.Fatalf("generation error = %v, want %q", err, check.want)
			}
		})
	}
}
