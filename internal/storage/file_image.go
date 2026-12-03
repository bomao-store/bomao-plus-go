package storage

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strconv"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	_ "golang.org/x/image/webp"
)

const (
	defaultImageMaxBytes     int64 = 20 << 20
	defaultImageMaxDimension       = 8192
	defaultImageMaxPixels    int64 = 25_000_000
	// Exporters can embed fonts or large path data. Keep a separate cap that
	// is generous enough for real icons but still bounds XML parsing cost.
	maxSVGBytes int64 = 5 << 20
)

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func stripUTF8BOM(payload []byte) []byte {
	return bytes.TrimPrefix(payload, utf8BOM)
}

// LooksLikeSVG detects SVG content by its root element instead of relying on
// MIME sniffing. Exporters often emit a UTF-8 BOM, an XML stylesheet
// processing instruction, a DOCTYPE or a prefixed <svg:svg> root, all of which
// make generic sniffers report text/xml or text/plain.
func LooksLikeSVG(payload []byte) bool {
	payload = stripUTF8BOM(payload)
	if len(payload) == 0 {
		return false
	}
	decoder := xml.NewDecoder(bytes.NewReader(payload))
	// SVGs exported by design tools sometimes use HTML named entities such as
	// &nbsp; even though plain XML does not define them.
	decoder.Entity = xml.HTMLEntity
	for i := 0; i < 64; i++ {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !strings.EqualFold(start.Name.Local, "svg") {
			return false
		}
		space := strings.TrimSpace(start.Name.Space)
		return space == "" || space == "http://www.w3.org/2000/svg"
	}
	return false
}

var (
	// ErrImageTooLarge is returned when an image exceeds the configured image
	// size limit (which is separate from the generic 100 MiB file limit).
	ErrImageTooLarge = errors.New("image exceeds the size limit")
	// ErrInvalidImage is returned when the payload is not a complete, decodable
	// image of an accepted format.
	ErrInvalidImage = errors.New("invalid image data")
	// ErrImageDimensions is returned when an image is too large to process.
	ErrImageDimensions = errors.New("image dimensions exceed the limit")
	// ErrSVGUnsafe is returned when an SVG contains active content or external
	// references.
	ErrSVGUnsafe = errors.New("svg contains unsafe content")
)

// ImageOptions configures server-side image validation.
type ImageOptions struct {
	MaxBytes     int64
	MaxDimension int
	MaxPixels    int64
	AllowSVG     bool
}

// SavedImage describes an image written by the local backend.
type SavedImage struct {
	SavedFile
	Width, Height    int
	ThumbnailWritten bool
}

type imageInfo struct {
	ContentType string
	Extension   string
	Width       int
	Height      int
	Thumbnail   bool
}

func normalizeImageOptions(options ImageOptions) ImageOptions {
	if options.MaxBytes <= 0 {
		options.MaxBytes = defaultImageMaxBytes
	}
	if options.MaxDimension <= 0 {
		options.MaxDimension = defaultImageMaxDimension
	}
	if options.MaxPixels <= 0 {
		options.MaxPixels = defaultImageMaxPixels
	}
	if options.MaxBytes > MaxUploadSize {
		options.MaxBytes = MaxUploadSize
	}
	return options
}

// SaveImageUpload validates and stores a multipart image. The original bytes
// are preserved for raster images; SVG payloads are written in sanitized form.
func (m *Manager) SaveImageUpload(originalName string, reader io.Reader, declaredSize int64) (*SavedImage, error) {
	if declaredSize > m.image.MaxBytes {
		return nil, ErrImageTooLarge
	}
	payload, err := io.ReadAll(io.LimitReader(reader, m.image.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > m.image.MaxBytes {
		return nil, ErrImageTooLarge
	}
	return m.SaveImageBytes(originalName, payload)
}

// SaveImageBytes validates and stores an in-memory image payload.
func (m *Manager) SaveImageBytes(originalName string, payload []byte) (*SavedImage, error) {
	if len(payload) == 0 {
		return nil, ErrInvalidImage
	}
	if int64(len(payload)) > m.image.MaxBytes {
		return nil, ErrImageTooLarge
	}
	info, stored, err := m.validateImage(payload)
	if err != nil {
		return nil, err
	}

	displayName := SafeOriginalName(originalName)
	baseName := strings.TrimSuffix(displayName, path.Ext(displayName))
	if baseName == "" {
		baseName = ""
	}
	uuidName := m.uuidName || baseName == ""
	saved, err := m.saveBytes(baseName, info.Extension, stored, uuidName)
	if err != nil {
		return nil, err
	}
	result := &SavedImage{
		SavedFile: *saved,
		Width:     info.Width,
		Height:    info.Height,
	}
	if info.Thumbnail {
		fullPath, pathErr := m.AbsolutePath(saved.Path)
		if pathErr == nil {
			if _, written, thumbErr := m.GenerateThumbnail(saved.Path, fullPath, info.ContentType); thumbErr == nil {
				result.ThumbnailWritten = written
			}
		}
	}
	return result, nil
}

func (m *Manager) validateImage(payload []byte) (*imageInfo, []byte, error) {
	payload = stripUTF8BOM(payload)
	if LooksLikeSVG(payload) {
		return validateSVGImage(payload, m.image)
	}
	detected := mimetype.Detect(payload)
	contentType := ""
	if detected != nil {
		contentType = strings.ToLower(strings.TrimSpace(strings.Split(detected.String(), ";")[0]))
	}
	switch contentType {
	case "image/png":
		return validateRaster(payload, "image/png", ".png", m.image)
	case "image/jpeg", "image/jpg":
		return validateRaster(payload, "image/jpeg", ".jpg", m.image)
	case "image/gif":
		return validateRaster(payload, "image/gif", ".gif", m.image)
	case "image/webp":
		return validateRaster(payload, "image/webp", ".webp", m.image)
	case "image/x-icon", "image/vnd.microsoft.icon":
		return &imageInfo{ContentType: "image/x-icon", Extension: ".ico"}, payload, nil
	case "image/svg+xml":
		return validateSVGImage(payload, m.image)
	default:
		return nil, nil, ErrUnsupportedImage
	}
}

func validateSVGImage(payload []byte, options ImageOptions) (*imageInfo, []byte, error) {
	if !options.AllowSVG {
		return nil, nil, ErrUnsupportedImage
	}
	if int64(len(payload)) > maxSVGBytes {
		return nil, nil, ErrImageTooLarge
	}
	sanitized, err := sanitizeSVG(payload)
	if err != nil {
		return nil, nil, err
	}
	width, height := imageDimensionsFromSVG(sanitized)
	if width > options.MaxDimension || height > options.MaxDimension ||
		(width > 0 && height > 0 && int64(width)*int64(height) > options.MaxPixels) {
		return nil, nil, ErrImageDimensions
	}
	return &imageInfo{
		ContentType: "image/svg+xml",
		Extension:   ".svg",
		Width:       width,
		Height:      height,
	}, sanitized, nil
}

func validateRaster(payload []byte, contentType, extension string, options ImageOptions) (*imageInfo, []byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(payload))
	if err != nil {
		return nil, nil, ErrInvalidImage
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, nil, ErrInvalidImage
	}
	if config.Width > options.MaxDimension || config.Height > options.MaxDimension {
		return nil, nil, ErrImageDimensions
	}
	pixels := int64(config.Width) * int64(config.Height)
	if pixels <= 0 || pixels > options.MaxPixels {
		return nil, nil, ErrImageDimensions
	}
	// Decode the full payload once to reject truncated or malformed files.
	if _, _, err := image.Decode(bytes.NewReader(payload)); err != nil {
		return nil, nil, ErrInvalidImage
	}
	thumbnail := contentType != "image/webp"
	return &imageInfo{
		ContentType: contentType,
		Extension:   extension,
		Width:       config.Width,
		Height:      config.Height,
		Thumbnail:   thumbnail,
	}, payload, nil
}

// sanitizeSVG parses an SVG with a strict element/attribute allowlist. It
// rejects active content (script, event handlers, javascript: URLs), external
// references and DOCTYPE/entity declarations. Unknown elements are omitted and
// unknown attributes are dropped rather than copied; the returned document is
// re-encoded from the token stream.
func svgUnsafe(stage string) error {
	return fmt.Errorf("%w: %s", ErrSVGUnsafe, stage)
}

func sanitizeSVG(payload []byte) ([]byte, error) {
	payload = stripUTF8BOM(payload)
	decoder := xml.NewDecoder(bytes.NewReader(payload))
	decoder.Strict = true
	decoder.Entity = xml.HTMLEntity

	var output bytes.Buffer
	encoder := xml.NewEncoder(&output)
	depth := 0
	skipDepth := 0
	rootSeen := false

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, svgUnsafe("xml parse")
		}
		if skipDepth > 0 {
			switch token.(type) {
			case xml.StartElement:
				skipDepth++
			case xml.EndElement:
				skipDepth--
			}
			continue
		}
		switch value := token.(type) {
		case xml.ProcInst:
			name := strings.ToLower(strings.TrimSpace(value.Target))
			if name == "xml" {
				if err := encoder.EncodeToken(value); err != nil {
					return nil, svgUnsafe("encode processing instruction")
				}
				continue
			}
			// Drop stylesheet/other processing instructions instead of rejecting
			// an otherwise valid icon; keeping them could load external content.
			continue
		case xml.Directive:
			if safeSVGDoctype(value) {
				// External-DTD-only doctypes are common in exported SVGs and are
				// safe to drop. The Go XML decoder does not fetch external DTDs.
				continue
			}
			// Internal subsets and entity declarations can be used for expansion
			// attacks.
			return nil, svgUnsafe("directive")
		case xml.StartElement:
			local := strings.ToLower(value.Name.Local)
			if depth == 0 {
				if local != "svg" {
					return nil, svgUnsafe("root element")
				}
				rootSeen = true
			}
			if !allowedSVGElement(local) {
				// Silence is safer than rejecting the whole document: skip the
				// element and all of its children (script, foreignObject, image,
				// metadata, filters, ...).
				skipDepth = 1
				continue
			}
			// Clear the namespace URI on the element and attributes: the encoder
			// would otherwise emit a redundant xmlns declaration for every node.
			// The root keeps its explicit default xmlns attribute below.
			elementName := value.Name
			elementName.Space = ""
			start := xml.StartElement{Name: elementName}
			rootHasXMLNS := false
			for _, attr := range value.Attr {
				name := strings.ToLower(attr.Name.Local)
				if strings.HasPrefix(name, "on") {
					continue
				}
				if name == "xmlns" || attr.Name.Space == "xmlns" || strings.HasPrefix(name, "xmlns:") {
					// Keep only the root's default namespace declaration. xlink
					// attributes are rewritten to plain href above.
					if depth == 0 && name == "xmlns" &&
						strings.TrimSpace(attr.Value) == "http://www.w3.org/2000/svg" {
						start.Attr = append(start.Attr, attr)
						rootHasXMLNS = true
					}
					continue
				}
				if !allowedSVGAttribute(name, attr.Name.Space) {
					continue
				}
				if !safeSVGAttributeValue(name, attr.Value) {
					if name == "style" {
						// Drop a style attribute with an external/CSS-expression
						// reference instead of rejecting an otherwise safe icon.
						continue
					}
					return nil, svgUnsafe("attribute value")
				}
				attrName := attr.Name
				attrName.Space = ""
				start.Attr = append(start.Attr, xml.Attr{Name: attrName, Value: attr.Value})
			}
			if depth == 0 && !rootHasXMLNS {
				start.Attr = append([]xml.Attr{{
					Name:  xml.Name{Local: "xmlns"},
					Value: "http://www.w3.org/2000/svg",
				}}, start.Attr...)
			}
			if err := encoder.EncodeToken(start); err != nil {
				return nil, svgUnsafe("encode start element")
			}
			depth++
		case xml.EndElement:
			if depth <= 0 {
				return nil, svgUnsafe("unbalanced end element")
			}
			end := value
			end.Name.Space = ""
			if err := encoder.EncodeToken(end); err != nil {
				return nil, svgUnsafe("encode end element")
			}
			depth--
		case xml.CharData:
			if err := encoder.EncodeToken(value); err != nil {
				return nil, svgUnsafe("encode processing instruction")
			}
		case xml.Comment:
			if err := encoder.EncodeToken(value); err != nil {
				return nil, svgUnsafe("encode processing instruction")
			}
		}
	}
	if skipDepth != 0 {
		return nil, svgUnsafe("unbalanced skipped element")
	}
	if !rootSeen || depth != 0 {
		return nil, svgUnsafe("unbalanced document")
	}
	if err := encoder.Flush(); err != nil {
		return nil, svgUnsafe("flush output")
	}
	if output.Len() == 0 {
		return nil, svgUnsafe("empty output")
	}
	return output.Bytes(), nil
}

func safeSVGDoctype(directive xml.Directive) bool {
	text := strings.TrimSpace(string(directive))
	lower := strings.ToLower(text)
	if !strings.HasPrefix(lower, "doctype") {
		return false
	}
	// An internal subset can define entities that expand during parsing.
	return !strings.Contains(text, "[") && !strings.Contains(lower, "<!entity")
}

func allowedSVGElement(name string) bool {
	switch name {
	case "svg", "g", "defs", "symbol", "use", "path", "rect", "circle",
		"ellipse", "line", "polyline", "polygon", "text", "tspan", "textpath",
		"title", "desc", "lineargradient", "radialgradient", "stop", "clippath",
		"mask", "pattern":
		return true
	default:
		return false
	}
}

func allowedSVGAttribute(name, space string) bool {
	if space == "xmlns" || name == "xmlns" || strings.HasPrefix(name, "xmlns:") {
		return true
	}
	switch name {
	case "id", "class", "style", "transform", "fill", "fill-opacity",
		"fill-rule", "stroke", "stroke-width", "stroke-linecap",
		"stroke-linejoin", "stroke-miterlimit", "stroke-dasharray",
		"stroke-dashoffset", "stroke-opacity", "opacity", "color", "display",
		"visibility", "d", "x", "y", "x1", "y1", "x2", "y2", "cx", "cy", "r",
		"rx", "ry", "width", "height", "points", "viewbox",
		"preserveaspectratio", "pathlength", "dx", "dy", "rotate",
		"textlength", "lengthadjust", "text-anchor", "font-family",
		"font-size", "font-weight", "font-style", "letter-spacing",
		"word-spacing", "dominant-baseline", "alignment-baseline", "offset",
		"stop-color", "stop-opacity", "gradientunits", "gradienttransform",
		"spreadmethod", "fx", "fy", "fr", "clippathunits", "maskunits",
		"maskcontentunits", "clip-path", "mask", "patternunits",
		"patterncontentunits", "patterntransform", "href", "xlink:href",
		"version", "baseprofile", "role", "focusable", "aria-label",
		"aria-hidden":
		return true
	}
	return strings.HasPrefix(name, "aria-")
}

func safeSVGAttributeValue(name, value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	if strings.Contains(lower, "javascript:") ||
		strings.Contains(lower, "vbscript:") ||
		strings.Contains(lower, "data:") ||
		strings.Contains(lower, "expression(") ||
		strings.Contains(lower, "@import") ||
		strings.Contains(lower, "url(http") ||
		strings.Contains(lower, "url(//") ||
		strings.Contains(lower, "url('http") ||
		strings.Contains(lower, "url(\"http") {
		return false
	}
	if name == "href" || strings.HasSuffix(name, ":href") {
		// Only fragment references (for <use>) are allowed. External files and
		// data URIs could load attacker-controlled content.
		return strings.HasPrefix(strings.TrimSpace(value), "#")
	}
	if name == "style" {
		return !strings.Contains(lower, "url(") && !strings.Contains(lower, "behavior")
	}
	return true
}

// IsSupportedImageContentType reports whether the content type is handled by
// the image pipeline. Unsupported image formats (for example BMP or TIFF) are
// left to the generic file path unless the caller explicitly requests image
// mode.
func IsSupportedImageContentType(contentType string) bool {
	return imageExtensionFromContentType(contentType) != ""
}

// imageExtensionFromContentType returns the canonical extension for an accepted
// image type.
func imageExtensionFromContentType(contentType string) string {
	switch strings.ToLower(strings.TrimSpace(contentType)) {
	case "image/png":
		return ".png"
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/svg+xml":
		return ".svg"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return ".ico"
	default:
		return ""
	}
}

// imageDimensionsFromSVG parses optional width/height attributes for callers
// that want to report dimensions. It is intentionally best-effort.
func imageDimensionsFromSVG(payload []byte) (int, int) {
	decoder := xml.NewDecoder(bytes.NewReader(payload))
	for {
		token, err := decoder.Token()
		if err != nil {
			return 0, 0
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if strings.ToLower(start.Name.Local) != "svg" {
			continue
		}
		width, height := 0, 0
		for _, attr := range start.Attr {
			switch strings.ToLower(attr.Name.Local) {
			case "width":
				if parsed, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(attr.Value), "px")); err == nil {
					width = parsed
				}
			case "height":
				if parsed, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(attr.Value), "px")); err == nil {
					height = parsed
				}
			}
		}
		return width, height
	}
}
