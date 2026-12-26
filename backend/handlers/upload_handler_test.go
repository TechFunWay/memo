package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"memo/config"

	"github.com/gin-gonic/gin"
)

func TestUploadImageReturnsCanonicalURL(t *testing.T) {
	previous := config.UploadDir
	config.UploadDir = t.TempDir()
	defer func() { config.UploadDir = previous }()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="image"; filename="手机照片.html"`},
		"Content-Type":        {"image/png"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte{0xff, 0xd8, 0xff, 0xd9}); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/upload/image", UploadImage)
	req := httptest.NewRequest(http.MethodPost, "/api/upload/image", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.Code, resp.Body.String())
	}

	var payload struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	dateDir := time.Now().Format("20060102")
	prefix := "/uploads/images/" + dateDir + "/"
	if !strings.HasPrefix(payload.URL, prefix) || !strings.HasSuffix(payload.URL, ".png") {
		t.Fatalf("unexpected upload url %q", payload.URL)
	}
	if strings.Contains(payload.URL, "/app/") {
		t.Fatalf("stored url must not be bound to a gateway prefix: %q", payload.URL)
	}
	saved := filepath.Join(config.UploadDir, "images", dateDir, strings.TrimPrefix(payload.URL, prefix))
	data, err := os.ReadFile(saved)
	if err != nil {
		t.Fatalf("saved image missing: %v", err)
	}
	if len(data) != 4 {
		t.Fatalf("saved image bytes=%d", len(data))
	}
}
func TestSafeImageExtension(t *testing.T) {
	for _, tc := range []struct {
		contentType string
		want        string
		ok          bool
	}{
		{"image/jpeg; charset=binary", ".jpg", true},
		{"image/png", ".png", true},
		{"image/webp", ".webp", true},
		{"image/heic", ".heic", true},
		{"image/svg+xml", "", false},
		{"text/html", "", false},
	} {
		got, ok := safeImageExtension(tc.contentType)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("safeImageExtension(%q)=(%q,%v), want (%q,%v)", tc.contentType, got, ok, tc.want, tc.ok)
		}
	}
}
