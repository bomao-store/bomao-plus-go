package storage

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/disintegration/imaging"
)

// ThumbnailPath resolves the cached thumbnail location for a stored relative
// path.
func (m *Manager) ThumbnailPath(relative string) (string, error) {
	return SafeJoin(m.ThumbnailRoot(), relative)
}

// CachedThumbnail returns an existing thumbnail without generating one. Public
// HTTP handlers must use this function so an unauthenticated request can never
// trigger image decoding.
func (m *Manager) CachedThumbnail(relative string) (string, bool, error) {
	clean, err := NormalizeRelativePath(relative)
	if err != nil {
		return "", false, err
	}
	thumbnailPath, err := SafeJoin(m.ThumbnailRoot(), clean)
	if err != nil {
		return "", false, err
	}
	info, err := os.Stat(thumbnailPath)
	if err == nil {
		if info.IsDir() {
			return "", false, ErrInvalidPath
		}
		return thumbnailPath, true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	return "", false, err
}

// GenerateThumbnail creates a compressed thumbnail for an image. It returns the
// original path and false when the file is not a supported raster image, is
// already small enough, or cannot be encoded. It is called at upload time and
// never from a public request.
func (m *Manager) GenerateThumbnail(relative, sourcePath, contentType string) (string, bool, error) {
	contentType = strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if !strings.HasPrefix(contentType, "image/") {
		return sourcePath, false, nil
	}
	// imaging cannot encode these formats; serving the original is preferable
	// to writing bytes with a misleading extension.
	switch contentType {
	case "image/svg+xml", "image/webp", "image/x-icon", "image/vnd.microsoft.icon":
		return sourcePath, false, nil
	}
	clean, err := NormalizeRelativePath(relative)
	if err != nil {
		return sourcePath, false, err
	}
	thumbnailPath, err := SafeJoin(m.ThumbnailRoot(), clean)
	if err != nil {
		return sourcePath, false, err
	}
	if existing, ok, err := m.CachedThumbnail(clean); err != nil {
		return sourcePath, false, err
	} else if ok {
		return existing, true, nil
	}

	sourceInfo, err := os.Stat(sourcePath)
	if err != nil || sourceInfo.IsDir() {
		if err != nil {
			return sourcePath, false, err
		}
		return sourcePath, false, ErrInvalidPath
	}
	sourceSizeKB := sourceInfo.Size() / 1024
	if sourceSizeKB <= int64(m.thumbnailSizeKB) {
		return sourcePath, false, nil
	}
	format, err := imaging.FormatFromExtension(filepath.Ext(thumbnailPath))
	if err != nil {
		return sourcePath, false, nil
	}
	image, err := imaging.Open(sourcePath, imaging.AutoOrientation(true))
	if err != nil {
		return sourcePath, false, err
	}
	ratio := float64(m.thumbnailSizeKB) / (float64(sourceInfo.Size()) / 1024.0)
	if ratio <= 0 {
		return sourcePath, false, nil
	}
	width := image.Bounds().Dx()
	height := image.Bounds().Dy()
	targetWidth := int(math.Round(float64(width) * ratio))
	targetHeight := int(math.Round(float64(height) * ratio))
	if targetWidth < 1 {
		targetWidth = 1
	}
	if targetHeight < 1 {
		targetHeight = 1
	}
	if targetWidth >= width && targetHeight >= height {
		return sourcePath, false, nil
	}
	resized := imaging.Resize(image, targetWidth, targetHeight, imaging.Lanczos)
	if err := os.MkdirAll(filepath.Dir(thumbnailPath), 0o755); err != nil {
		return sourcePath, false, err
	}
	temporary := thumbnailPath + ".tmp" + filepath.Ext(thumbnailPath)
	output, err := os.Create(temporary)
	if err != nil {
		return sourcePath, false, err
	}
	encodeErr := imaging.Encode(output, resized, format, imaging.JPEGQuality(82))
	closeErr := output.Close()
	if encodeErr != nil {
		_ = os.Remove(temporary)
		return sourcePath, false, encodeErr
	}
	if closeErr != nil {
		_ = os.Remove(temporary)
		return sourcePath, false, closeErr
	}
	// If compression did not help, keep using the original file. The thumbnail
	// URL still resolves because the serving handler falls back to the original.
	if thumbnailInfo, err := os.Stat(temporary); err == nil && thumbnailInfo.Size() >= sourceInfo.Size() {
		_ = os.Remove(temporary)
		return sourcePath, false, nil
	}
	if err := os.Rename(temporary, thumbnailPath); err != nil {
		_ = os.Remove(temporary)
		return sourcePath, false, err
	}
	return thumbnailPath, true, nil
}

// EnsureThumbnail preserves the older helper contract: return a cached
// thumbnail when present, otherwise generate one and fall back to the original.
// New code should call CachedThumbnail (serving) or GenerateThumbnail (upload).
func (m *Manager) EnsureThumbnail(relative, sourcePath, contentType string) (string, bool, error) {
	if existing, ok, err := m.CachedThumbnail(relative); err != nil {
		return sourcePath, false, err
	} else if ok {
		return existing, true, nil
	}
	return m.GenerateThumbnail(relative, sourcePath, contentType)
}
