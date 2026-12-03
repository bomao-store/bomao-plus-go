package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bomaos-admin-api-go/internal/config"
)

const testOnePixelPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func postFormContext(t *testing.T, values url.Values) (*Handler, string, *http.Request) {
	t.Helper()
	base := t.TempDir()
	cfg := &config.Config{}
	cfg.App.UploadBaseDir = base
	request, err := http.NewRequest(http.MethodPost, "/api/file/upload/base64",
		strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return &Handler{Cfg: cfg}, base, request
}

type uploadResult struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

func TestUploadBase64RejectsNonImageData(t *testing.T) {
	values := url.Values{
		"base64":   {"data:text/plain;base64,aGVsbG8="},
		"fileName": {"hello.png"},
	}
	handler, _, request := postFormContext(t, values)
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload/base64")
	context.Request = request
	handler.UploadBase64(context)

	var result uploadResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	if result.Code == 0 || result.Message != "不支持的图片格式" {
		t.Fatalf("result = %+v, want code!=0 and an unsupported format message", result)
	}
	if !strings.Contains(result.Error, "data:image") {
		t.Fatalf("error = %q, want an unsupported data URI message", result.Error)
	}
}

func TestUploadBase64RejectsMissingPayload(t *testing.T) {
	values := url.Values{"fileName": {"hello.png"}}
	handler, _, request := postFormContext(t, values)
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload/base64")
	context.Request = request
	handler.UploadBase64(context)

	var result uploadResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	if result.Code == 0 || result.Message != "base64 数据格式不正确" {
		t.Fatalf("result = %+v, want code!=0 and a base64 format message", result)
	}
	if !strings.Contains(result.Error, "base64") {
		t.Fatalf("error = %q, want a base64 validation message", result.Error)
	}
}

func TestUploadBase64RejectsTraversalFileName(t *testing.T) {
	values := url.Values{
		"base64":   {"data:image/png;base64," + testOnePixelPNG},
		"fileName": {"../../evil.png"},
	}
	handler, base, request := postFormContext(t, values)
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload/base64")
	context.Request = request
	handler.UploadBase64(context)

	var result uploadResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	if result.Code == 0 || !strings.Contains(result.Error, "invalid file path") {
		t.Fatalf("result = %+v, want an invalid file path error", result)
	}
	for _, candidate := range []string{
		filepath.Join(base, "evil.png"),
		filepath.Join(base, "upload", "evil.png"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			t.Fatalf("traversal file was written: %s", candidate)
		}
	}
}
