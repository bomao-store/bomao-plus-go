package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/config"
)

func testFileHandler(baseDir string) *Handler {
	cfg := &config.Config{}
	cfg.App.UploadBaseDir = baseDir
	return &Handler{Cfg: cfg}
}

func testGinContext(method, target string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(method, target, nil)
	return context, recorder
}

func writeTestUpload(t *testing.T, baseDir, relative, content string) {
	t.Helper()
	full := filepath.Join(baseDir, "upload", "file", filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFileEndpointsRejectPathTraversal(t *testing.T) {
	handler := testFileHandler(t.TempDir())
	cases := []struct {
		name   string
		dir    string
		file   string
		handle func(*Handler, *gin.Context)
	}{
		{"preview parent", "20240131", "../../etc/passwd", (*Handler).Preview},
		{"preview dir dotdot", "..", "etc/passwd", (*Handler).Preview},
		{"preview windows", "20240131", `..\..\windows\win.ini`, (*Handler).Preview},
		{"preview drive", "20240131", `C:\Windows\win.ini`, (*Handler).Preview},
		{"preview stream", "20240131", "file.txt:stream", (*Handler).Preview},
		{"download parent", "20240131", "../../etc/passwd", (*Handler).Download},
		{"thumbnail parent", "20240131", "../../etc/passwd", (*Handler).Thumbnail},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			context, recorder := testGinContext(http.MethodGet, "/api/file/x")
			context.Params = gin.Params{
				{Key: "dir", Value: testCase.dir},
				{Key: "name", Value: testCase.file},
			}
			testCase.handle(handler, context)
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404; body=%s", recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), "404 Not Found") {
				t.Fatalf("body does not contain the Java-style 404 page: %s", recorder.Body.String())
			}
		})
	}
}

func TestPreviewServesFile(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20240131/hello.txt", "hello world")
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20240131/hello.txt")
	context.Params = gin.Params{
		{Key: "dir", Value: "20240131"},
		{Key: "name", Value: "hello.txt"},
	}
	handler.Preview(context)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.String() != "hello world" {
		t.Fatalf("body = %q, want hello world", recorder.Body.String())
	}
}

func TestPreviewSupportsRangeRequests(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20240131/range.txt", strings.Repeat("a", 100))
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20240131/range.txt")
	context.Request.Header.Set("Range", "bytes=0-9")
	context.Params = gin.Params{
		{Key: "dir", Value: "20240131"},
		{Key: "name", Value: "range.txt"},
	}
	handler.Preview(context)
	if recorder.Code != http.StatusPartialContent {
		t.Fatalf("status = %d, want 206; body=%s", recorder.Code, recorder.Body.String())
	}
	if recorder.Body.Len() != 10 {
		t.Fatalf("range body length = %d, want 10", recorder.Body.Len())
	}
	if got := recorder.Header().Get("Content-Range"); got != "bytes 0-9/100" {
		t.Fatalf("Content-Range = %q, want bytes 0-9/100", got)
	}
}

func TestServePreviewFallbackServesNestedPath(t *testing.T) {
	base := t.TempDir()
	writeTestUpload(t, base, "20240131/sub/deep.txt", "nested")
	handler := testFileHandler(base)
	context, recorder := testGinContext(http.MethodGet, "/api/file/20240131/sub/deep.txt")
	context.Request.URL.Path = "/api/file/20240131/sub/deep.txt"
	if !handler.ServePreviewFallback(context) {
		t.Fatal("ServePreviewFallback did not handle a nested upload path")
	}
	if recorder.Code != http.StatusOK || recorder.Body.String() != "nested" {
		t.Fatalf("status=%d body=%q, want 200 nested", recorder.Code, recorder.Body.String())
	}
}

func TestServePreviewFallbackRejectsTraversal(t *testing.T) {
	handler := testFileHandler(t.TempDir())
	context, recorder := testGinContext(http.MethodGet, "/api/file/x")
	context.Request.URL.Path = "/api/file/20240131/../../../../etc/passwd"
	if !handler.ServePreviewFallback(context) {
		t.Fatal("ServePreviewFallback should claim /api/file/... traversal requests")
	}
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestServePreviewFallbackOnlyHandlesPreviewPaths(t *testing.T) {
	handler := testFileHandler(t.TempDir())
	cases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/system/user/page"},
		{http.MethodGet, "/api/file/download/a/b"},
		{http.MethodGet, "/api/file/thumbnail/a/b"},
		{http.MethodGet, "/api/file/onlydir"},
		{http.MethodPost, "/api/file/20240131/a.txt"},
	}
	for _, testCase := range cases {
		context, _ := testGinContext(testCase.method, testCase.path)
		context.Request.URL.Path = testCase.path
		if handler.ServePreviewFallback(context) {
			t.Fatalf("%s %s should not be handled by ServePreviewFallback", testCase.method, testCase.path)
		}
	}
}
