package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"memo/config"
	"memo/fnos"
)

func TestDualEntryRouteIsolation(t *testing.T) {
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>memo</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	direct := NewRouter(fnos.Config{}, webDir, nil)
	gateway := NewRouter(fnos.Config{Enabled: true, Prefix: "/app/techfunway-memo"}, webDir, nil)
	for _, tc := range []struct {
		name    string
		handler http.Handler
		path    string
		want    int
	}{
		{"direct root", direct, "/", http.StatusOK},
		{"direct health", direct, "/api/health", http.StatusOK},
		{"direct fnos login absent", direct, "/api/auth/fnos/login", http.StatusNotFound},
		{"direct fnos entry absent", direct, "/fnos-entry.html", http.StatusNotFound},
		{"direct unknown api", direct, "/api/not-a-route", http.StatusNotFound},
		{"direct gateway prefix blocked", direct, "/app/techfunway-memo/api/health", http.StatusNotFound},
		{"gateway bare api blocked", gateway, "/api/health", http.StatusNotFound},
		{"gateway health", gateway, "/app/techfunway-memo/api/health", http.StatusOK},
		{"gateway root", gateway, "/app/techfunway-memo/", http.StatusOK},
		{"gateway outside blocked", gateway, "/admin", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s, want %d", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}

func TestStripGatewayHeaders(t *testing.T) {
	handler := stripGatewayHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name := range r.Header {
			t.Fatalf("direct request retained header %s", name)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Header.Set("X-Trim-Userid", "1")
	req.Header.Set("X-Trim-Username", "forged")
	req.Header.Set("X-Trim-Isadmin", "true")
	req.Header.Set("X-Trim-Custom", "forged")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status=%d", w.Code)
	}
}
func TestUploadStaticRoutesByEntry(t *testing.T) {
	previous := config.UploadDir
	config.UploadDir = t.TempDir()
	defer func() { config.UploadDir = previous }()

	if err := os.MkdirAll(filepath.Join(config.UploadDir, "images", "20261217"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config.UploadDir, "images", "20261217", "photo.png"), []byte("image-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	webDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("<html>memo</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	direct := NewRouter(fnos.Config{}, webDir, nil)
	gateway := NewRouter(fnos.Config{Enabled: true, Prefix: "/app/techfunway-memo"}, webDir, nil)

	for _, tc := range []struct {
		name    string
		handler http.Handler
		path    string
		want    int
	}{
		{"direct upload", direct, "/uploads/images/20261217/photo.png", http.StatusOK},
		{"gateway prefixed upload", gateway, "/app/techfunway-memo/uploads/images/20261217/photo.png", http.StatusOK},
		{"gateway root upload blocked", gateway, "/uploads/images/20261217/photo.png", http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s, want %d", w.Code, w.Body.String(), tc.want)
			}
			if tc.want == http.StatusOK && w.Body.String() != "image-bytes" {
				t.Fatalf("body=%q", w.Body.String())
			}
		})
	}
}
