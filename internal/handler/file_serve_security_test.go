package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPreviewSetsNosniff(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20260101/hello.txt", "hello")
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20260101/hello.txt")
	context.Params = gin.Params{{Key: "dir", Value: "20260101"}, {Key: "name", Value: "hello.txt"}}
	handler.Preview(context)
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestPreviewForcesAttachmentForActiveContent(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20260101/evil.html", "<html><script>alert(1)</script></html>")
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20260101/evil.html")
	context.Params = gin.Params{{Key: "dir", Value: "20260101"}, {Key: "name", Value: "evil.html"}}
	handler.Preview(context)
	if got := recorder.Header().Get("Content-Disposition"); got == "" {
		t.Fatalf("Content-Disposition is empty, want attachment")
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Fatalf("Content-Type = %q, want application/octet-stream", got)
	}
}

func TestPreviewSVGAddsSandboxCSP(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20260101/icon.svg", `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20260101/icon.svg")
	context.Params = gin.Params{{Key: "dir", Value: "20260101"}, {Key: "name", Value: "icon.svg"}}
	handler.Preview(context)
	if got := recorder.Header().Get("Content-Security-Policy"); got == "" {
		t.Fatalf("Content-Security-Policy is empty, want a sandbox policy")
	}
}

func TestThumbnailNeverGeneratesOnRequest(t *testing.T) {
	base := t.TempDir()
	relative := "20260101/photo.png"
	full := filepath.Join(base, "upload", "file", filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, pngPayload(t), 0o644); err != nil {
		t.Fatal(err)
	}
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/thumbnail/20260101/photo.png")
	context.Params = gin.Params{{Key: "dir", Value: "20260101"}, {Key: "name", Value: "photo.png"}}
	handler.Thumbnail(context)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	thumbnail := filepath.Join(base, "upload", "thumbnail", filepath.FromSlash(relative))
	if _, err := os.Stat(thumbnail); err == nil {
		t.Fatalf("thumbnail was generated during a public request: %s", thumbnail)
	}
}
