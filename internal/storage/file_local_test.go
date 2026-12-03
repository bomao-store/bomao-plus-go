package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaveUploadSanitizesOriginalName(t *testing.T) {
	base := t.TempDir()
	manager := New(Options{BaseDir: base, Location: time.UTC})
	saved, err := manager.SaveUpload("../../evil.txt", strings.NewReader("hello"), 5)
	if err != nil {
		t.Fatalf("SaveUpload returned error: %v", err)
	}
	if strings.Contains(saved.Path, "..") || strings.Contains(saved.Path, "\\") {
		t.Fatalf("saved path contains traversal syntax: %q", saved.Path)
	}
	if filepath.Base(filepath.FromSlash(saved.Path)) != "evil.txt" {
		t.Fatalf("saved name = %q, want evil.txt", filepath.Base(saved.Path))
	}
	full := filepath.Join(manager.UploadRoot(), filepath.FromSlash(saved.Path))
	if _, err := os.Stat(full); err != nil {
		t.Fatalf("uploaded file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "evil.txt")); err == nil {
		t.Fatalf("upload escaped the upload root")
	}
}

func TestSaveUploadAddsCollisionSuffix(t *testing.T) {
	manager := New(Options{BaseDir: t.TempDir(), Location: time.UTC})
	first, err := manager.SaveUpload("note.txt", strings.NewReader("one"), 3)
	if err != nil {
		t.Fatalf("first SaveUpload returned error: %v", err)
	}
	second, err := manager.SaveUpload("note.txt", strings.NewReader("two"), 3)
	if err != nil {
		t.Fatalf("second SaveUpload returned error: %v", err)
	}
	if first.Path == second.Path {
		t.Fatalf("colliding uploads produced the same path: %q", first.Path)
	}
	if filepath.Base(filepath.FromSlash(second.Path)) != "note(2).txt" {
		t.Fatalf("second upload name = %q, want note(2).txt", filepath.Base(second.Path))
	}
}

func TestSaveUploadRejectsTooLarge(t *testing.T) {
	manager := New(Options{BaseDir: t.TempDir(), Location: time.UTC})
	_, err := manager.SaveUpload("big.bin", strings.NewReader(""), MaxUploadSize+1)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("SaveUpload error = %v, want ErrFileTooLarge", err)
	}
}

func TestSaveUploadUUIDName(t *testing.T) {
	manager := New(Options{BaseDir: t.TempDir(), UUIDName: true, Location: time.UTC})
	saved, err := manager.SaveUpload(`C:\fakepath\photo.png`, strings.NewReader("png"), 3)
	if err != nil {
		t.Fatalf("SaveUpload returned error: %v", err)
	}
	name := filepath.Base(filepath.FromSlash(saved.Path))
	if !strings.HasSuffix(name, ".png") {
		t.Fatalf("UUID file name = %q, want a .png suffix", name)
	}
	if len(name) != len("0123456789abcdef0123456789abcdef.png") {
		t.Fatalf("UUID file name = %q, want 32 hex characters plus extension", name)
	}
}

func TestManagerRootsAreUnderBaseDir(t *testing.T) {
	base := t.TempDir()
	manager := New(Options{BaseDir: base})
	for _, root := range []string{manager.UploadRoot(), manager.ThumbnailRoot(), manager.PDFRoot()} {
		rel, err := filepath.Rel(base, root)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("storage root %q escapes base dir %q", root, base)
		}
	}
}
