package storage

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabriel-vasile/mimetype"
)

// Options configures a local storage manager.
type Options struct {
	// BaseDir is the application upload base directory. Files are placed in
	// BaseDir/upload/file/yyyyMMdd/ and thumbnails in BaseDir/upload/thumbnail/.
	BaseDir string
	// UUIDName mirrors config.upload-uuid-name. When false the original name
	// (with a numeric suffix on collision) is used.
	UUIDName bool
	// ThumbnailSizeKB mirrors config.thumbnail-size: the maximum thumbnail size
	// in kilobytes before scaling down. Values <= 0 fall back to 60.
	ThumbnailSizeKB int
	// OpenOfficeHome is either the soffice binary or an office installation
	// directory. When empty, office documents are served as-is.
	OpenOfficeHome string
	// Location controls the yyyyMMdd upload directory. Defaults to time.Local.
	Location *time.Location
	// Image configures server-side image validation.
	Image ImageOptions
}

// SavedFile describes a file written by the local backend.
type SavedFile struct {
	// Path is the slash-separated path stored in sys_file_record.path, e.g.
	// "20240131/9f86d081....png".
	Path string
	// Name is the on-disk base name.
	Name string
	// Size is the number of bytes written.
	Size int64
	// ContentType is the detected MIME type (Tika equivalent).
	ContentType string
}

// Manager owns the storage layout. It is cheap to construct per request.
type Manager struct {
	baseDir         string
	uuidName        bool
	thumbnailSizeKB int
	openOfficeHome  string
	location        *time.Location
	image           ImageOptions
}

// New builds a Manager from Options.
func New(options Options) *Manager {
	base := strings.TrimSpace(options.BaseDir)
	if base == "" {
		base = "."
	}
	if absolute, err := filepath.Abs(base); err == nil {
		base = absolute
	}
	location := options.Location
	if location == nil {
		location = time.Local
	}
	thumbnailSize := options.ThumbnailSizeKB
	if thumbnailSize <= 0 {
		thumbnailSize = 60
	}
	return &Manager{
		baseDir:         base,
		uuidName:        options.UUIDName,
		thumbnailSizeKB: thumbnailSize,
		openOfficeHome:  strings.TrimSpace(options.OpenOfficeHome),
		location:        location,
		image:           normalizeImageOptions(options.Image),
	}
}

// BaseDir returns the absolute upload base directory.
func (m *Manager) BaseDir() string { return m.baseDir }

// UploadRoot is the directory for original files.
func (m *Manager) UploadRoot() string { return filepath.Join(m.baseDir, "upload", "file") }

// ThumbnailRoot is the directory for generated thumbnails.
func (m *Manager) ThumbnailRoot() string { return filepath.Join(m.baseDir, "upload", "thumbnail") }

// PDFRoot is the directory for cached office-to-PDF conversions.
func (m *Manager) PDFRoot() string { return filepath.Join(m.baseDir, "upload", "pdf") }

// DateDir returns the current yyyyMMdd upload subdirectory.
func (m *Manager) DateDir() string { return time.Now().In(m.location).Format("20060102") }

// AbsolutePath resolves a stored relative path to an absolute local path.
func (m *Manager) AbsolutePath(relative string) (string, error) {
	return SafeJoin(m.UploadRoot(), relative)
}

// SaveUpload stores a multipart upload under the yyyyMMdd directory. The
// caller is responsible for enforcing MaxUploadSize; it is re-checked here.
func (m *Manager) SaveUpload(originalName string, reader io.Reader, size int64) (*SavedFile, error) {
	if size > MaxUploadSize {
		return nil, ErrFileTooLarge
	}
	displayName := SafeOriginalName(originalName)
	extension := path.Ext(displayName)

	dateDir := m.DateDir()
	uuidName := m.uuidName || displayName == ""
	baseName := ""
	if uuidName {
		generated, err := randomBaseName()
		if err != nil {
			return nil, err
		}
		baseName = generated
	} else {
		baseName = strings.TrimSuffix(displayName, extension)
	}

	file, relative, err := m.createFile(dateDir, baseName, extension)
	if err != nil {
		return nil, err
	}
	written, copyErr := io.Copy(file, io.LimitReader(reader, MaxUploadSize+1))
	closeErr := file.Close()
	if copyErr != nil {
		_ = os.Remove(file.Name())
		return nil, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(file.Name())
		return nil, closeErr
	}
	if written > MaxUploadSize {
		_ = os.Remove(file.Name())
		return nil, ErrFileTooLarge
	}
	contentType := DetectContentType(file.Name())
	return &SavedFile{
		Path:        relative,
		Name:        path.Base(relative),
		Size:        written,
		ContentType: contentType,
	}, nil
}

// Result is a small view over a write used by the base64 path.
func (m *Manager) saveBytes(name, extension string, payload []byte, forceUUID bool) (*SavedFile, error) {
	dateDir := m.DateDir()
	uuidName := forceUUID || name == ""
	baseName := name
	if uuidName {
		generated, err := randomBaseName()
		if err != nil {
			return nil, err
		}
		baseName = generated
	}
	file, relative, err := m.createFile(dateDir, baseName, extension)
	if err != nil {
		return nil, err
	}
	_, writeErr := file.Write(payload)
	closeErr := file.Close()
	if writeErr != nil {
		_ = os.Remove(file.Name())
		return nil, writeErr
	}
	if closeErr != nil {
		_ = os.Remove(file.Name())
		return nil, closeErr
	}
	return &SavedFile{
		Path:        relative,
		Name:        path.Base(relative),
		Size:        int64(len(payload)),
		ContentType: DetectContentType(file.Name()),
	}, nil
}

// createFile opens a new file exclusively, adding "(2)", "(3)", ... on name
// collisions exactly like FileServerUtil.getUploadFile.
func (m *Manager) createFile(dateDir, baseName, extension string) (*os.File, string, error) {
	root := m.UploadRoot()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dateDir)), 0o755); err != nil {
		return nil, "", err
	}
	if baseName == "" {
		baseName = "file"
	}
	for attempt := 1; attempt <= 10_000; attempt++ {
		name := baseName + extension
		if attempt > 1 {
			name = fmt.Sprintf("%s(%d)%s", baseName, attempt, extension)
		}
		full, err := SafeJoin(root, dateDir, name)
		if err != nil {
			return nil, "", err
		}
		file, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			return file, path.Join(dateDir, name), nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return nil, "", err
	}
	return nil, "", fmt.Errorf("cannot allocate a unique file name for %q", baseName+extension)
}

// DeleteLocalFiles removes the original and thumbnail for a stored relative
// path. External URLs are ignored. Missing files are not treated as errors.
func (m *Manager) DeleteLocalFiles(relative string) []error {
	clean, err := NormalizeRelativePath(relative)
	if err != nil {
		return nil
	}
	var result []error
	for _, root := range []string{m.UploadRoot(), m.ThumbnailRoot()} {
		full, err := SafeJoin(root, clean)
		if err != nil {
			continue
		}
		if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
			result = append(result, err)
		}
	}
	return result
}

// DetectContentType returns a Tika-like MIME type for a file on disk.
func DetectContentType(filePath string) string {
	if detected, err := mimetype.DetectFile(filePath); err == nil && detected != nil {
		return detected.String()
	}
	return "application/octet-stream"
}

// IsImageContentType reports whether a MIME type is an image type.
func IsImageContentType(contentType string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentType)), "image/")
}

func randomBaseName() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

// DeleteFileIfExists is a small helper used by the office conversion cache.
func deleteFileIfExists(name string) {
	if strings.TrimSpace(name) != "" {
		_ = os.Remove(name)
	}
}
