package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// convertibleExtensions mirrors OpenOfficeUtil.CAN_CONVERTER_FILES.
var convertibleExtensions = map[string]struct{}{
	".doc": {}, ".docx": {}, ".xls": {}, ".xlsx": {}, ".ppt": {}, ".pptx": {},
}

// IsOfficeDocument reports whether a file can be converted to PDF for preview.
func IsOfficeDocument(fileName string) bool {
	_, ok := convertibleExtensions[strings.ToLower(path.Ext(fileName))]
	return ok
}

// ConvertToPDF converts an office document with
//
//	soffice --headless --convert-to pdf --outdir <dir> <source>
//
// and caches the result under upload/pdf. The PDF cache key is derived from the
// absolute source path, mirroring OpenOfficeUtil's per-path cache. When office
// conversion is not configured, ErrStorageNotConfigured is returned and the
// caller should serve the original document.
func (m *Manager) ConvertToPDF(sourcePath string) (string, error) {
	if m.openOfficeHome == "" {
		return "", ErrStorageNotConfigured
	}
	if !IsOfficeDocument(sourcePath) {
		return "", ErrUnsupportedImage
	}
	sourceAbsolute, err := filepath.Abs(sourcePath)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(sourceAbsolute); err != nil || info.IsDir() {
		if err != nil {
			return "", err
		}
		return "", ErrInvalidPath
	}
	cacheName := pdfCacheName(sourceAbsolute)
	cachePath := filepath.Join(m.PDFRoot(), cacheName)
	if info, err := os.Stat(cachePath); err == nil && !info.IsDir() && info.Size() > 0 {
		return cachePath, nil
	}
	if err := os.MkdirAll(m.PDFRoot(), 0o755); err != nil {
		return "", err
	}

	soffice, err := resolveSoffice(m.openOfficeHome)
	if err != nil {
		return "", err
	}

	// Convert into a private directory so concurrent conversions of files with
	// the same base name cannot overwrite each other's output.
	tempDir, err := os.MkdirTemp(m.PDFRoot(), ".convert-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempDir)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, soffice,
		"--headless", "--convert-to", "pdf", "--outdir", tempDir, sourceAbsolute)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("soffice convert failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	produced, err := findPDF(tempDir)
	if err != nil {
		return "", err
	}
	if err := moveFile(produced, cachePath); err != nil {
		return "", err
	}
	return cachePath, nil
}

func pdfCacheName(sourceAbsolute string) string {
	sum := sha256.Sum256([]byte(sourceAbsolute))
	return hex.EncodeToString(sum[:]) + ".pdf"
}

func findPDF(directory string) (string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".pdf") {
			return filepath.Join(directory, entry.Name()), nil
		}
	}
	return "", errors.New("soffice produced no pdf output")
}

func moveFile(source, destination string) error {
	if err := os.Rename(source, destination); err == nil {
		return nil
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	temp := destination + ".tmp"
	output, err := os.Create(temp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		_ = os.Remove(temp)
		return err
	}
	if err := output.Close(); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return os.Rename(temp, destination)
}

// resolveSoffice accepts either a soffice executable or an OpenOffice/LibreOffice
// installation directory.
func resolveSoffice(configured string) (string, error) {
	configured = strings.TrimSpace(configured)
	if configured == "" {
		return "", ErrStorageNotConfigured
	}
	info, statErr := os.Stat(configured)
	if statErr == nil {
		if !info.IsDir() {
			return configured, nil
		}
		for _, candidate := range []string{
			"soffice",
			"soffice.exe",
			filepath.Join("program", "soffice"),
			filepath.Join("program", "soffice.exe"),
			filepath.Join("Contents", "MacOS", "soffice"),
		} {
			full := filepath.Join(configured, candidate)
			if candidateInfo, err := os.Stat(full); err == nil && !candidateInfo.IsDir() {
				return full, nil
			}
		}
		return "", fmt.Errorf("cannot find soffice under %s", configured)
	}
	if !strings.ContainsAny(configured, `/\`) {
		if resolved, err := exec.LookPath(configured); err == nil {
			return resolved, nil
		}
	}
	return "", fmt.Errorf("cannot find soffice executable %s", configured)
}
