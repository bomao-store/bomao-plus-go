package storage

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// onePixelPNG is a valid 1x1 transparent PNG.
const onePixelPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func validPNGDataURI() string {
	return "data:image/png;base64," + onePixelPNG
}

func TestParseImageDataURIValid(t *testing.T) {
	contentType, payload, err := ParseImageDataURI(validPNGDataURI())
	if err != nil {
		t.Fatalf("ParseImageDataURI returned error: %v", err)
	}
	if contentType != "image/png" {
		t.Fatalf("content type = %q, want image/png", contentType)
	}
	want, err := base64.StdEncoding.DecodeString(onePixelPNG)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != string(want) {
		t.Fatalf("decoded payload does not match the source PNG")
	}
}

func TestParseImageDataURIRejectsInvalidPayloads(t *testing.T) {
	notAnImage := base64.StdEncoding.EncodeToString([]byte("this is definitely not an image"))
	cases := map[string]error{
		"plain base64":                        ErrUnsupportedBase64,
		"data:text/plain;base64,AAAA":         ErrUnsupportedBase64,
		"data:image/png,AAAA":                 ErrUnsupportedBase64,
		"data:image/../../etc;base64,AAAA":    ErrUnsupportedBase64,
		"data:image/png;base64,":              ErrInvalidBase64,
		"data:image/png;base64,!!!!":          ErrInvalidBase64,
		"data:image/png;base64," + notAnImage: ErrUnsupportedBase64,
	}
	for input, want := range cases {
		if _, _, err := ParseImageDataURI(input); !errors.Is(err, want) {
			t.Fatalf("ParseImageDataURI(%q) error = %v, want %v", input, err, want)
		}
	}
}

func TestSaveBase64WritesUnderUploadRoot(t *testing.T) {
	base := t.TempDir()
	manager := New(Options{BaseDir: base, Location: time.UTC})
	saved, err := manager.SaveBase64(validPNGDataURI(), "avatar.png")
	if err != nil {
		t.Fatalf("SaveBase64 returned error: %v", err)
	}
	if !strings.HasSuffix(saved.Path, "/avatar.png") && saved.Path != "avatar.png" {
		t.Fatalf("saved path = %q, want a .../avatar.png path", saved.Path)
	}
	if saved.ContentType != "image/png" {
		t.Fatalf("content type = %q, want image/png", saved.ContentType)
	}
	full := filepath.Join(manager.UploadRoot(), filepath.FromSlash(saved.Path))
	data, err := os.ReadFile(full)
	if err != nil {
		t.Fatalf("saved file cannot be read: %v", err)
	}
	if len(data) != int(saved.Size) || len(data) == 0 {
		t.Fatalf("saved size = %d, file length = %d", saved.Size, len(data))
	}
}

func TestSaveBase64GeneratesUUIDName(t *testing.T) {
	manager := New(Options{BaseDir: t.TempDir(), Location: time.UTC})
	saved, err := manager.SaveBase64(validPNGDataURI(), "")
	if err != nil {
		t.Fatalf("SaveBase64 returned error: %v", err)
	}
	if !strings.HasSuffix(saved.Path, ".png") {
		t.Fatalf("generated path = %q, want a .png suffix", saved.Path)
	}
	name := filepath.Base(filepath.FromSlash(saved.Path))
	if len(name) != len("0123456789abcdef0123456789abcdef.png") {
		t.Fatalf("generated name = %q, want a 32-character uuid plus extension", name)
	}
}

func TestSaveBase64RejectsTraversalFileName(t *testing.T) {
	base := t.TempDir()
	manager := New(Options{BaseDir: base, Location: time.UTC})
	names := []string{
		"../../evil.png",
		"..\\evil.png",
		"nested/evil.png",
		"/evil.png",
		"C:\\evil.png",
	}
	for _, name := range names {
		if _, err := manager.SaveBase64(validPNGDataURI(), name); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("SaveBase64(fileName=%q) error = %v, want ErrInvalidPath", name, err)
		}
	}
	for _, candidate := range []string{
		filepath.Join(base, "evil.png"),
		filepath.Join(base, "upload", "evil.png"),
		filepath.Join(base, "nested ", "evil.png"),
	} {
		if _, err := os.Stat(candidate); err == nil {
			t.Fatalf("traversal file was written outside the date directory: %s", candidate)
		}
	}
}
