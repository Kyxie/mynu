package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/kyxie/mynu/internal/httpapi"
)

func TestAppShellCacheHeaders(t *testing.T) {
	assets := fstest.MapFS{
		"index.html": {Data: []byte("<!doctype html><title>Mynu</title>")},
		"sw.js":      {Data: []byte("self.addEventListener('fetch', () => {})")},
	}
	handler := httpapi.Handler(nil, nil, assets, nil)
	for _, test := range []struct {
		path    string
		status  int
		control string
	}{
		{"/", http.StatusOK, "no-cache"},
		{"/index.html", http.StatusMovedPermanently, "no-cache"},
		{"/sw.js", http.StatusOK, "no-store"},
	} {
		t.Run(test.path, func(t *testing.T) {
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, test.path, nil))
			if res.Code != test.status {
				t.Fatalf("status = %d, want %d", res.Code, test.status)
			}
			if got := res.Header().Get("Cache-Control"); got != test.control {
				t.Errorf("Cache-Control = %q, want %q", got, test.control)
			}
		})
	}
}
