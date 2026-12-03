// Package storage implements the self-hosted local disk file backend used by
// the file controller. Every path that originates from a request or from a
// database row must pass through NormalizeRelativePath or SafeJoin before it is
// used on disk.
package storage

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

// DefaultMaxUploadSize is the default per-file upload limit (4 GiB). The
// running server overrides MaxUploadSize from FILE_MAX_UPLOAD_MB.
const DefaultMaxUploadSize int64 = 4096 << 20

// MaxUploadSize is the per-file upload limit shared by every upload endpoint.
// It is written once during startup before the HTTP server begins serving.
var MaxUploadSize int64 = DefaultMaxUploadSize

// SetMaxUploadSize updates the shared upload limit. Non-positive values keep
// the current limit.
func SetMaxUploadSize(size int64) {
	if size > 0 {
		MaxUploadSize = size
	}
}

var (
	// ErrInvalidPath is returned for absolute paths, path traversal attempts
	// and names containing NUL bytes or Windows-specific path syntax.
	ErrInvalidPath = errors.New("invalid file path")
	// ErrFileTooLarge is returned when an upload exceeds MaxUploadSize.
	ErrFileTooLarge = errors.New("file exceeds the upload limit")
	// ErrInvalidBase64 is returned when the base64 payload cannot be decoded.
	ErrInvalidBase64 = errors.New("base64 data error")
	// ErrUnsupportedBase64 is returned for data URIs that are not image data.
	ErrUnsupportedBase64 = errors.New("only data:image/...;base64 data is allowed")
	// ErrUnsupportedImage is returned when an image format cannot be handled.
	ErrUnsupportedImage = errors.New("unsupported image format")
	// ErrStorageNotConfigured is returned when a required backend setting is
	// missing.
	ErrStorageNotConfigured = errors.New("storage is not configured")
)

// NormalizeRelativePath cleans a stored relative path and rejects anything that
// could escape the configured storage root. It always returns forward slashes.
func NormalizeRelativePath(value string) (string, error) {
	if strings.ContainsRune(value, 0) {
		return "", ErrInvalidPath
	}
	// Treat backslashes as separators on every platform so a Windows-style
	// traversal cannot slip through when the server runs on Unix.
	value = strings.ReplaceAll(value, "\\", "/")
	// Java records keep a leading slash for locally uploaded files.
	value = strings.TrimLeft(value, "/")
	if value == "" {
		return "", ErrInvalidPath
	}
	clean := path.Clean(value)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", ErrInvalidPath
	}
	// A colon enables Windows drive letters and NTFS alternate data streams.
	if strings.Contains(clean, ":") {
		return "", ErrInvalidPath
	}
	return clean, nil
}

// SafeJoin joins untrusted path elements under base and verifies that the
// result remains inside base.
func SafeJoin(base string, elements ...string) (string, error) {
	parts := make([]string, 0, len(elements))
	for _, element := range elements {
		if strings.ContainsRune(element, 0) {
			return "", ErrInvalidPath
		}
		element = strings.ReplaceAll(element, "\\", "/")
		element = strings.Trim(element, "/")
		if element == "" {
			continue
		}
		parts = append(parts, element)
	}
	if len(parts) == 0 {
		return "", ErrInvalidPath
	}
	relative, err := NormalizeRelativePath(strings.Join(parts, "/"))
	if err != nil {
		return "", err
	}
	baseAbsolute, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	full := filepath.Join(baseAbsolute, filepath.FromSlash(relative))
	checked, err := filepath.Rel(baseAbsolute, full)
	if err != nil || filepath.IsAbs(checked) || checked == ".." ||
		strings.HasPrefix(checked, ".."+string(filepath.Separator)) {
		return "", ErrInvalidPath
	}
	return full, nil
}

// SafeOriginalName extracts a displayable file name from a multipart upload.
// Browsers may submit full paths (for example C:\fakepath\a.png), so only the
// base name is retained. An empty result means the caller should generate a
// name.
func SafeOriginalName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || name == "/" {
		return ""
	}
	name = strings.ReplaceAll(name, "\x00", "")
	if strings.Contains(name, ":") {
		return ""
	}
	return name
}

// IsSafeFileName reports whether name is a plain file name that may be used
// directly inside an upload directory.
func IsSafeFileName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	if strings.ContainsAny(name, "/\\\x00:") {
		return false
	}
	return true
}

// IsRemoteStoredPath reports whether a sys_file_record.path value is an
// external URL from legacy data rather than a local relative path.
func IsRemoteStoredPath(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}
