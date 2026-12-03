package handler

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bomaos-admin-api-go/internal/config"
)

func multipartUploadRequest(t *testing.T, field, fileName string, payload []byte, values map[string]string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile(field, fileName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	for key, value := range values {
		if err := writer.WriteField(key, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/file/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request
}

func pngPayload(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(x * 20), uint8(y * 20), 128, 255})
		}
	}
	var payload bytes.Buffer
	if err := png.Encode(&payload, img); err != nil {
		t.Fatal(err)
	}
	return payload.Bytes()
}

func testUploadHandler(base string) *Handler {
	cfg := &config.Config{}
	cfg.App.UploadBaseDir = base
	cfg.App.ImageMaxUploadMB = 20
	cfg.App.ImageMaxDimension = 4096
	cfg.App.ImageMaxPixels = 25_000_000
	cfg.App.UploadAllowSVG = true
	return &Handler{Cfg: cfg}
}

func decodeUploadResult(t *testing.T, recorder *httptest.ResponseRecorder) uploadResult {
	t.Helper()
	var result uploadResult
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, recorder.Body.String())
	}
	return result
}

func assertNoUploadedFiles(t *testing.T, base string) {
	t.Helper()
	root := filepath.Join(base, "upload")
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("upload failure left files behind: %v", files)
	}
}

func TestUploadImageRejectsDisguisedNonImage(t *testing.T) {
	base := t.TempDir()
	handler := testUploadHandler(base)
	request := multipartUploadRequest(t, "file", "evil.png", []byte("<html><script>alert(1)</script>"), map[string]string{"type": "image"})
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload")
	context.Request = request
	handler.Upload(context)

	result := decodeUploadResult(t, recorder)
	if result.Code == 0 || !strings.Contains(result.Error, "unsupported image") {
		t.Fatalf("result = %+v, want an unsupported image failure", result)
	}
	assertNoUploadedFiles(t, base)
}

func TestUploadImageAcceptsSVGWithBOMAndDoctype(t *testing.T) {
	base := t.TempDir()
	handler := testUploadHandler(base)
	payload := []byte("\ufeff" + `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd"><svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	request := multipartUploadRequest(t, "file", "icon.svg", payload, map[string]string{"type": "image"})
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload")
	context.Request = request
	handler.Upload(context)

	result := decodeUploadResult(t, recorder)
	// The test handler has no database, so persistence fails; the upload must
	// not fail at the SVG detection/validation stage.
	if strings.Contains(strings.ToLower(result.Error), "unsupported image") ||
		strings.Contains(strings.ToLower(result.Error), "svg contains unsafe") {
		t.Fatalf("result = %+v, want SVG validation to pass", result)
	}
	assertNoUploadedFiles(t, base)
}

func TestUploadImageCleansUpWhenRecordInsertFails(t *testing.T) {
	base := t.TempDir()
	handler := testUploadHandler(base)
	request := multipartUploadRequest(t, "file", "cover.png", pngPayload(t), map[string]string{"type": "image"})
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload")
	context.Request = request
	handler.Upload(context)

	result := decodeUploadResult(t, recorder)
	if result.Code == 0 {
		t.Fatalf("result = %+v, want a database failure", result)
	}
	assertNoUploadedFiles(t, base)
}

func TestUploadImageWorksWithPicUploadAlias(t *testing.T) {
	base := t.TempDir()
	handler := testUploadHandler(base)
	request := multipartUploadRequest(t, "image", "cover.png", pngPayload(t), nil)
	context, recorder := testGinContext(http.MethodPost, "/api/file/pic_upload")
	context.Request = request
	handler.PicUpload(context)

	result := decodeUploadResult(t, recorder)
	if result.Code == 0 {
		t.Fatalf("result = %+v, want a database failure (no fake success)", result)
	}
	assertNoUploadedFiles(t, base)
}

func TestUploadBase64CleansUpWhenRecordInsertFails(t *testing.T) {
	base := t.TempDir()
	handler := testUploadHandler(base)
	encoded := base64.StdEncoding.EncodeToString(pngPayload(t))
	values := url.Values{"base64": {encoded}, "fileName": {"avatar.png"}}
	request := httptest.NewRequest(http.MethodPost, "/api/file/upload/base64",
		strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	context, recorder := testGinContext(http.MethodPost, "/api/file/upload/base64")
	context.Request = request
	handler.UploadBase64(context)

	result := decodeUploadResult(t, recorder)
	if result.Code == 0 {
		t.Fatalf("result = %+v, want a database failure", result)
	}
	assertNoUploadedFiles(t, base)
}

func TestLocalURLsEscapeUnsafePathSegments(t *testing.T) {
	fileURL, thumbnailURL, downloadURL := localURLs("https://api.example.com/api/file", "20260101/a b#c%.png", "image/png")
	if strings.Contains(fileURL, " ") || strings.Contains(fileURL, "#") {
		t.Fatalf("file URL was not escaped: %s", fileURL)
	}
	if !strings.Contains(fileURL, "20260101/") || !strings.HasSuffix(fileURL, ".png") {
		t.Fatalf("unexpected file URL: %s", fileURL)
	}
	if !strings.Contains(thumbnailURL, "/thumbnail/") || !strings.Contains(downloadURL, "/download/") {
		t.Fatalf("unexpected thumbnail/download URLs: %s %s", thumbnailURL, downloadURL)
	}
}
