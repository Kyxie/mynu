package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed static
var web embed.FS

type dish struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type meal struct {
	Date string `json:"date"`
	Slot string `json:"slot"`
	Dish string `json:"dish"`
}

func (m meal) valid() bool {
	_, err := time.Parse(time.DateOnly, m.Date)
	return err == nil && slices.Contains([]string{"breakfast", "lunch", "dinner", "snack"}, m.Slot)
}

type menu struct {
	Dishes []dish `json:"dishes"`
	Meals  []meal `json:"meals"`
}
type store struct {
	mu                sync.Mutex
	dataDir, photoDir string
}

func (s *store) handler() http.Handler {
	// The scratch image has no system MIME database.
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	mime.AddExtensionType(".woff", "font/woff")
	mime.AddExtensionType(".woff2", "font/woff2")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/menu", s.handleMenu)
	mux.HandleFunc("POST /api/dishes", s.handleMenu)
	mux.HandleFunc("PATCH /api/dishes/{id}", s.handleMenu)
	mux.HandleFunc("DELETE /api/dishes/{id}", s.handleMenu)
	mux.HandleFunc("PUT /api/meals/{date}/{slot}/{id}", s.handleMenu)
	mux.HandleFunc("DELETE /api/meals/{date}/{slot}/{id}", s.handleMenu)
	mux.HandleFunc("GET /api/photos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if _, err := hex.DecodeString(id); len(id) != 32 || err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		http.ServeFile(w, r, filepath.Join(s.photoDir, id+".jpg"))
	})
	mux.HandleFunc("GET /api/", http.NotFound)
	assets, _ := fs.Sub(web, "static")
	mux.Handle("GET /", http.FileServerFS(assets))
	return http.NewCrossOriginProtection().Handler(mux)
}

func (s *store) handleMenu(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var name string
	var photo []byte
	if r.Method == "POST" || r.Method == "PATCH" {
		r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
		if err := r.ParseMultipartForm(6 << 20); err != nil {
			http.Error(w, "Invalid form", 400)
			return
		}
		name = strings.TrimSpace(r.PostFormValue("name"))
		if name == "" || utf8.RuneCountInString(name) > 80 {
			http.Error(w, "Invalid dish name", 400)
			return
		}
		if r.Method == "POST" {
			f, _, err := r.FormFile("photo")
			if err != nil {
				http.Error(w, "Photo required", 400)
				return
			}
			defer f.Close()
			photo, err = io.ReadAll(f)
			cfg, decodeErr := jpeg.DecodeConfig(bytes.NewReader(photo))
			if err != nil || decodeErr != nil || cfg.Width > 1920 || cfg.Height > 1920 {
				http.Error(w, "Invalid photo", 400)
				return
			}
			if _, err = jpeg.Decode(bytes.NewReader(photo)); err != nil {
				http.Error(w, "Invalid photo", 400)
				return
			}
		}
	}

	// Each mutation reads the last committed snapshot and replaces it atomically.
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.dataDir, "menu.json")
	data := menu{Dishes: []dish{}, Meals: []meal{}}
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, &data)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Menu unavailable", 500)
		return
	}

	id := r.PathValue("id")
	index := slices.IndexFunc(data.Dishes, func(d dish) bool { return d.ID == id })
	if id != "" && index < 0 {
		http.Error(w, "Dish unavailable", 404)
		return
	}
	var created, removed string
	switch {
	case r.Method == "GET":
	case r.Method == "POST":
		key := make([]byte, 16)
		rand.Read(key)
		id = hex.EncodeToString(key)
		entry := meal{r.PostFormValue("date"), r.PostFormValue("slot"), id}
		if entry.Date != "" || entry.Slot != "" {
			if !entry.valid() {
				http.Error(w, "Invalid meal", 400)
				return
			}
			data.Meals = append(data.Meals, entry)
		}
		created = filepath.Join(s.photoDir, id+".jpg")
		if err := os.WriteFile(created, photo, 0600); err != nil {
			os.Remove(created)
			http.Error(w, "Photo unavailable", 500)
			return
		}
		data.Dishes = append([]dish{{id, name}}, data.Dishes...)
	case r.PathValue("slot") != "":
		entry := meal{r.PathValue("date"), r.PathValue("slot"), id}
		if !entry.valid() {
			http.Error(w, "Invalid meal", 400)
			return
		}
		i := slices.Index(data.Meals, entry)
		if r.Method == "PUT" && i < 0 {
			data.Meals = append(data.Meals, entry)
		}
		if r.Method == "DELETE" && i >= 0 {
			data.Meals = slices.Delete(data.Meals, i, i+1)
		}
	case r.Method == "PATCH":
		data.Dishes[index].Name = name
	case r.Method == "DELETE":
		if slices.ContainsFunc(data.Meals, func(m meal) bool { return m.Dish == id }) {
			http.Error(w, "Dish is in use", 409)
			return
		}
		data.Dishes = slices.Delete(data.Dishes, index, index+1)
		removed = filepath.Join(s.photoDir, id+".jpg")
	}
	body, _ := json.Marshal(data)
	if r.Method != "GET" {
		tmp := path + ".tmp"
		if os.WriteFile(tmp, body, 0600) != nil || os.Rename(tmp, path) != nil {
			if created != "" {
				os.Remove(created)
			}
			http.Error(w, "Could not save menu", 500)
			return
		}
		if removed != "" {
			os.Remove(removed)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func main() {
	s := store{dataDir: "/data", photoDir: "/photos"}
	for _, dir := range []string{s.dataDir, s.photoDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			log.Fatal("Storage unavailable")
		}
	}
	server := http.Server{Addr: ":8080", Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 45 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second}
	log.Print("Mynu listening on :8080")
	log.Fatal(server.ListenAndServe())
}
