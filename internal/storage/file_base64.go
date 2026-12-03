package storage

import (
	"encoding/base64"
	"strings"

	"github.com/gabriel-vasile/mimetype"
)

const imageDataURIPrefix = "data:image/"
const base64Marker = ";base64,"

// ParseImageDataURI validates a data:image/...;base64,... URI and returns the
// detected MIME type plus the decoded bytes. The MIME type is detected from the
// payload (not trusted from the header) so a text payload cannot masquerade as
// an image.
func ParseImageDataURI(value string) (string, []byte, error) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, imageDataURIPrefix) {
		return "", nil, ErrUnsupportedBase64
	}
	markerIndex := strings.Index(value, base64Marker)
	if markerIndex < 0 || markerIndex <= len(imageDataURIPrefix) {
		return "", nil, ErrUnsupportedBase64
	}
	subtype := value[len(imageDataURIPrefix):markerIndex]
	if !validImageSubtype(subtype) {
		return "", nil, ErrUnsupportedBase64
	}
	encoded := value[markerIndex+len(base64Marker):]
	if encoded == "" {
		return "", nil, ErrInvalidBase64
	}
	// Refuse obviously oversized payloads before allocating the decoded buffer.
	if int64(len(encoded)) > int64(base64.StdEncoding.EncodedLen(int(MaxUploadSize)))+4 {
		return "", nil, ErrFileTooLarge
	}
	payload, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", nil, ErrInvalidBase64
	}
	if len(payload) == 0 {
		return "", nil, ErrInvalidBase64
	}
	if int64(len(payload)) > MaxUploadSize {
		return "", nil, ErrFileTooLarge
	}
	detected := mimetype.Detect(payload)
	if detected == nil || !IsImageContentType(detected.String()) {
		return "", nil, ErrUnsupportedBase64
	}
	return detected.String(), payload, nil
}

// SaveBase64 writes a data:image/...;base64,... payload under the upload root.
// When fileName is blank a UUID-style name is generated; otherwise the supplied
// name must be a plain file name (no separators or ".."). The stored extension
// always follows the detected image format, not the supplied name.
func (m *Manager) SaveBase64(data string, fileName string) (*SavedImage, error) {
	_, payload, err := ParseImageDataURI(data)
	if err != nil {
		return nil, err
	}
	fileName = strings.TrimSpace(fileName)
	if fileName != "" && !IsSafeFileName(fileName) {
		return nil, ErrInvalidPath
	}
	return m.SaveImageBytes(fileName, payload)
}

func validImageSubtype(subtype string) bool {
	if subtype == "" {
		return false
	}
	for _, r := range subtype {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '.', r == '+', r == '-':
		default:
			return false
		}
	}
	return true
}
