package storage

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func encodeTestPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x*31 + y*17) % 255),
				G: uint8((x*13 + y*29) % 255),
				B: uint8((x*7 + y*11) % 255),
				A: 255,
			})
		}
	}
	var output bytes.Buffer
	if err := png.Encode(&output, img); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func encodeTestJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 128, 255})
		}
	}
	var output bytes.Buffer
	if err := jpeg.Encode(&output, img, nil); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func encodeTestGIF(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{
		color.Black,
		color.White,
	})
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.SetColorIndex(x, y, uint8((x+y)%2))
		}
	}
	var output bytes.Buffer
	if err := gif.Encode(&output, img, nil); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func testImageManager(t *testing.T) *Manager {
	t.Helper()
	return New(Options{
		BaseDir:         t.TempDir(),
		Location:        time.UTC,
		ThumbnailSizeKB: 1,
		Image: ImageOptions{
			MaxBytes:     1 << 20,
			MaxDimension: 512,
			MaxPixels:    512 * 512,
			AllowSVG:     true,
		},
	})
}

func TestSaveImageUploadAcceptsRasterFormats(t *testing.T) {
	cases := []struct {
		name        string
		payload     []byte
		extension   string
		contentType string
	}{
		{"png", encodeTestPNG(t, 32, 32), ".png", "image/png"},
		{"jpeg", encodeTestJPEG(t, 32, 32), ".jpg", "image/jpeg"},
		{"gif", encodeTestGIF(t, 32, 32), ".gif", "image/gif"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			manager := testImageManager(t)
			saved, err := manager.SaveImageUpload("cover.php", bytes.NewReader(testCase.payload), int64(len(testCase.payload)))
			if err != nil {
				t.Fatalf("SaveImageUpload returned error: %v", err)
			}
			if !strings.HasSuffix(saved.Path, testCase.extension) {
				t.Fatalf("saved path = %q, want extension %s", saved.Path, testCase.extension)
			}
			if saved.ContentType != testCase.contentType {
				t.Fatalf("content type = %q, want %q", saved.ContentType, testCase.contentType)
			}
			if saved.Width != 32 || saved.Height != 32 {
				t.Fatalf("dimensions = %dx%d, want 32x32", saved.Width, saved.Height)
			}
			if _, err := os.Stat(filepath.Join(manager.UploadRoot(), filepath.FromSlash(saved.Path))); err != nil {
				t.Fatalf("saved image missing: %v", err)
			}
		})
	}
}

func TestSaveImageUploadGeneratesThumbnailEagerly(t *testing.T) {
	manager := testImageManager(t)
	payload := encodeTestPNG(t, 256, 256)
	saved, err := manager.SaveImageUpload("cover.png", bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatalf("SaveImageUpload returned error: %v", err)
	}
	if !saved.ThumbnailWritten {
		t.Fatal("expected an eager thumbnail to be written")
	}
	thumbnailPath, ok, err := manager.CachedThumbnail(saved.Path)
	if err != nil || !ok {
		t.Fatalf("CachedThumbnail = %q, %v, %v; want an existing thumbnail", thumbnailPath, ok, err)
	}
	if _, err := os.Stat(thumbnailPath); err != nil {
		t.Fatalf("thumbnail file missing: %v", err)
	}
}

func TestSaveImageUploadRejectsInvalidContent(t *testing.T) {
	manager := testImageManager(t)
	_, err := manager.SaveImageUpload("fake.png", strings.NewReader("<html><script>alert(1)</script></html>"), 40)
	if !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("error = %v, want ErrUnsupportedImage", err)
	}
}

func TestSaveImageUploadRejectsTruncatedImage(t *testing.T) {
	manager := testImageManager(t)
	payload := encodeTestPNG(t, 64, 64)
	payload = payload[:len(payload)/2]
	_, err := manager.SaveImageUpload("broken.png", bytes.NewReader(payload), int64(len(payload)))
	if !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("error = %v, want ErrInvalidImage", err)
	}
}

func TestSaveImageUploadRejectsOversizedDimensions(t *testing.T) {
	manager := testImageManager(t)
	payload := encodeTestPNG(t, 600, 1)
	_, err := manager.SaveImageUpload("wide.png", bytes.NewReader(payload), int64(len(payload)))
	if !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("error = %v, want ErrImageDimensions", err)
	}
}

func TestSaveImageUploadRejectsOversizedPayload(t *testing.T) {
	manager := testImageManager(t)
	payload := encodeTestPNG(t, 64, 64)
	if _, err := manager.SaveImageUpload("large.png", bytes.NewReader(payload), 2<<20); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("error = %v, want ErrImageTooLarge", err)
	}
}

func TestSaveImageUploadSanitizesSVG(t *testing.T) {
	manager := testImageManager(t)
	payload := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10"><script>alert(1)</script><path d="M0 0 L10 10" onload="alert(1)" fill="#fff"/></svg>`)
	saved, err := manager.SaveImageUpload("icon.svg", bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatalf("SaveImageUpload returned error: %v", err)
	}
	if !strings.HasSuffix(saved.Path, ".svg") || saved.ContentType != "image/svg+xml" {
		t.Fatalf("saved = %+v, want svg", saved)
	}
	data, err := os.ReadFile(filepath.Join(manager.UploadRoot(), filepath.FromSlash(saved.Path)))
	if err != nil {
		t.Fatal(err)
	}
	output := strings.ToLower(string(data))
	if strings.Contains(output, "<script") || strings.Contains(output, "onload") {
		t.Fatalf("sanitized SVG still contains active content: %s", data)
	}
	if !strings.Contains(output, "<path") {
		t.Fatalf("sanitized SVG lost the safe path element: %s", data)
	}
}

func TestSaveImageUploadRejectsUnsafeSVGReference(t *testing.T) {
	manager := testImageManager(t)
	payload := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><use href="https://evil.example/x.svg"/></svg>`)
	if _, err := manager.SaveImageUpload("icon.svg", bytes.NewReader(payload), int64(len(payload))); !errors.Is(err, ErrSVGUnsafe) {
		t.Fatalf("error = %v, want ErrSVGUnsafe", err)
	}
}

func TestSaveImageUploadRejectsSVGInternalSubset(t *testing.T) {
	manager := testImageManager(t)
	payload := []byte(`<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg">&xxe;</svg>`)
	if _, err := manager.SaveImageUpload("icon.svg", bytes.NewReader(payload), int64(len(payload))); !errors.Is(err, ErrSVGUnsafe) {
		t.Fatalf("error = %v, want ErrSVGUnsafe", err)
	}
}

func TestSaveImageUploadRejectsSVGWhenDisabled(t *testing.T) {
	manager := New(Options{
		BaseDir:  t.TempDir(),
		Location: time.UTC,
		Image:    ImageOptions{MaxBytes: 1 << 20, MaxDimension: 512, MaxPixels: 512 * 512},
	})
	payload := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	if _, err := manager.SaveImageUpload("icon.svg", bytes.NewReader(payload), int64(len(payload))); !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("error = %v, want ErrUnsupportedImage", err)
	}
}

func TestCachedThumbnailDoesNotGenerate(t *testing.T) {
	manager := testImageManager(t)
	relative := "20260101/missing.png"
	path, ok, err := manager.CachedThumbnail(relative)
	if err != nil {
		t.Fatalf("CachedThumbnail returned error: %v", err)
	}
	if ok || path != "" {
		t.Fatalf("CachedThumbnail = %q, %v; want no cached thumbnail", path, ok)
	}
	if _, err := os.Stat(filepath.Join(manager.ThumbnailRoot(), filepath.FromSlash(relative))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("thumbnail was created unexpectedly: %v", err)
	}
}
