package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeRelativePathAcceptsSafePaths(t *testing.T) {
	cases := map[string]string{
		"20240131/photo.png":        "20240131/photo.png",
		"/20240131/photo.png":       "20240131/photo.png",
		"20240131/./photo.png":      "20240131/photo.png",
		"20240131\\photo.png":       "20240131/photo.png",
		"20240131/nested/photo.png": "20240131/nested/photo.png",
	}
	for input, want := range cases {
		got, err := NormalizeRelativePath(input)
		if err != nil {
			t.Fatalf("NormalizeRelativePath(%q) returned error: %v", input, err)
		}
		if got != want {
			t.Fatalf("NormalizeRelativePath(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeRelativePathRejectsTraversal(t *testing.T) {
	cases := []string{
		"",
		"/",
		".",
		"..",
		"../etc/passwd",
		"20240131/../../etc/passwd",
		"20240131/..\\..\\windows\\win.ini",
		"C:\\Windows\\win.ini",
		"20240131/file.txt:stream",
		"20240131/\x00file.txt",
	}
	for _, input := range cases {
		if _, err := NormalizeRelativePath(input); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("NormalizeRelativePath(%q) error = %v, want ErrInvalidPath", input, err)
		}
	}
}

func TestSafeJoinStaysUnderBase(t *testing.T) {
	base := t.TempDir()
	full, err := SafeJoin(base, "20240131", "nested", "photo.png")
	if err != nil {
		t.Fatalf("SafeJoin returned error: %v", err)
	}
	want := filepath.Join(base, "20240131", "nested", "photo.png")
	if full != want {
		t.Fatalf("SafeJoin = %q, want %q", full, want)
	}
	if rel, err := filepath.Rel(base, full); err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("SafeJoin escaped base: rel=%q err=%v", rel, err)
	}

	// A leading slash is treated as a relative path (Java records may store it).
	full, err = SafeJoin(base, "/20240131/photo.png")
	if err != nil {
		t.Fatalf("SafeJoin leading slash returned error: %v", err)
	}
	if rel, err := filepath.Rel(base, full); err != nil || strings.HasPrefix(rel, "..") {
		t.Fatalf("SafeJoin leading slash escaped base: rel=%q err=%v", rel, err)
	}
}

func TestSafeJoinRejectsTraversal(t *testing.T) {
	base := t.TempDir()
	cases := [][]string{
		{".."},
		{"20240131", "../../etc/passwd"},
		{"20240131/../../etc/passwd"},
		{"..", "etc", "passwd"},
		{"20240131", "\x00file"},
		{"C:\\Windows\\win.ini"},
	}
	for _, elements := range cases {
		if _, err := SafeJoin(base, elements...); !errors.Is(err, ErrInvalidPath) {
			t.Fatalf("SafeJoin(%q) error = %v, want ErrInvalidPath", elements, err)
		}
	}
}

func TestSafeOriginalNameStripsClientPaths(t *testing.T) {
	cases := map[string]string{
		"C:\\fakepath\\photo.png": "photo.png",
		"../../evil.txt":          "evil.txt",
		"nested/dir/file.txt":     "file.txt",
		"  spaced.txt  ":          "spaced.txt",
		"..":                      "",
		"C:\\secret.txt":          "secret.txt",
	}
	for input, want := range cases {
		if got := SafeOriginalName(input); got != want {
			t.Fatalf("SafeOriginalName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDeleteLocalFilesIgnoresTraversalAndExternalURLs(t *testing.T) {
	base := t.TempDir()
	outside := filepath.Join(base, "outside.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	manager := New(Options{BaseDir: base})
	if errs := manager.DeleteLocalFiles("../outside.txt"); len(errs) != 0 {
		t.Fatalf("DeleteLocalFiles returned errors for traversal path: %v", errs)
	}
	if errs := manager.DeleteLocalFiles("https://cdn.example.com/a.png"); len(errs) != 0 {
		t.Fatalf("DeleteLocalFiles returned errors for remote URL: %v", errs)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("outside file was removed: %v", err)
	}
}
