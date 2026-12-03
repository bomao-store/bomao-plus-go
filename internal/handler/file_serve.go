package handler

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/storage"
)

// Preview implements GET /api/file/:dir/:name. Office documents are converted
// to PDF when OPEN_OFFICE_HOME is configured; otherwise the original file is
// served. Range requests and 206 responses are handled by http.ServeContent.
func (h *Handler) Preview(c *gin.Context) {
	h.serveUploadedFile(c, false, "", true)
}

// Download implements GET /api/file/download/:dir/:name with a forced
// attachment using the original file name stored in sys_file_record.
func (h *Handler) Download(c *gin.Context) {
	fullPath, relative, err := h.requestedUploadPath(c)
	if err != nil {
		writeFileNotFound(c)
		return
	}
	downloadName := ""
	if h.dbAvailable() {
		var record model.FileRecord
		query := h.Svc.Store.DB.Table(record.TableName()).Where("path = ?", relative)
		if err := query.Take(&record).Error; err != nil {
			// Java records created on Windows may contain a leading slash.
			if err := h.Svc.Store.DB.Table(record.TableName()).
				Where("path = ?", "/"+relative).Take(&record).Error; err != nil {
				record = model.FileRecord{}
			}
		}
		downloadName = model.StringValue(record.Name)
	}
	h.serveFullFile(c, fullPath, true, downloadName, false)
}

// Thumbnail implements GET /api/file/thumbnail/:dir/:name. It serves a cached
// thumbnail when one exists and otherwise falls back to the original file. It
// never generates image data on a public request.
func (h *Handler) Thumbnail(c *gin.Context) {
	fullPath, relative, err := h.requestedUploadPath(c)
	if err != nil {
		writeFileNotFound(c)
		return
	}
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		writeFileNotFound(c)
		return
	}
	manager := h.fileManager()
	thumbnailPath, ok, err := manager.CachedThumbnail(relative)
	if err != nil || !ok || strings.TrimSpace(thumbnailPath) == "" {
		// Never generate a thumbnail from a public request; serve the original.
		thumbnailPath = fullPath
	}
	h.serveFullFile(c, thumbnailPath, false, "", false)
}

// servePreviewRequest handles legacy GET /api/file/{dir}/{name...} requests
// that contain additional slashes and therefore do not match Gin's
// /api/file/:dir/:name route. It is intended for the router's NoRoute handler;
// the return value reports whether the request was handled.
func (h *Handler) servePreviewRequest(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet {
		return false
	}
	const prefix = "/api/file/"
	requestPath := c.Request.URL.Path
	if !strings.HasPrefix(requestPath, prefix) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(requestPath, prefix), "/")
	if len(parts) < 2 {
		return false
	}
	switch parts[0] {
	case "", "download", "thumbnail":
		return false
	}
	name := strings.Join(parts[1:], "/")
	if strings.TrimSpace(name) == "" {
		return false
	}
	fullPath, err := storage.SafeJoin(h.fileManager().UploadRoot(), parts[0], name)
	if err != nil {
		writeFileNotFound(c)
		return true
	}
	h.serveFullFile(c, fullPath, false, "", true)
	return true
}

// ServePreviewFallback is the exported form of servePreviewRequest so the
// router package can call it from its NoRoute handler.
func (h *Handler) ServePreviewFallback(c *gin.Context) bool {
	return h.servePreviewRequest(c)
}

func (h *Handler) serveUploadedFile(c *gin.Context, forceDownload bool, downloadName string, allowConversion bool) {
	fullPath, _, err := h.requestedUploadPath(c)
	if err != nil {
		writeFileNotFound(c)
		return
	}
	h.serveFullFile(c, fullPath, forceDownload, downloadName, allowConversion)
}

// requestedUploadPath resolves :dir/:name under the configured upload root and
// returns both the absolute path and the normalized relative path.
func (h *Handler) requestedUploadPath(c *gin.Context) (string, string, error) {
	dir := strings.TrimSpace(c.Param("dir"))
	name := strings.TrimSpace(c.Param("name"))
	if dir == "" || name == "" {
		return "", "", storage.ErrInvalidPath
	}
	relative, err := storage.NormalizeRelativePath(dir + "/" + name)
	if err != nil {
		return "", "", err
	}
	full, err := storage.SafeJoin(h.fileManager().UploadRoot(), relative)
	if err != nil {
		return "", "", err
	}
	return full, relative, nil
}

// serveFullFile writes a local file with content type detection, cache headers
// and single-range support.
func (h *Handler) serveFullFile(c *gin.Context, fullPath string, forceDownload bool, downloadName string, allowConversion bool) {
	file, err := os.Open(fullPath)
	if err != nil {
		writeFileNotFound(c)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		writeFileNotFound(c)
		return
	}

	serveFile := file
	serveInfo := info
	contentType := storage.DetectContentType(fullPath)
	if allowConversion && storage.IsOfficeDocument(fullPath) {
		if pdfPath, err := h.fileManager().ConvertToPDF(fullPath); err == nil && pdfPath != "" {
			if pdfFile, err := os.Open(pdfPath); err == nil {
				if pdfInfo, statErr := pdfFile.Stat(); statErr == nil && !pdfInfo.IsDir() {
					defer pdfFile.Close()
					serveFile = pdfFile
					serveInfo = pdfInfo
					contentType = "application/pdf"
				} else {
					_ = pdfFile.Close()
				}
			}
		}
	}

	header := c.Writer.Header()
	header.Set("Cache-Control", "public")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", fmt.Sprintf("\"%d-%d\"", serveInfo.Size(), serveInfo.ModTime().UnixMilli()))
	inlineSVG := !forceDownload && strings.HasPrefix(strings.ToLower(contentType), "image/svg")
	if inlineSVG {
		header.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	// Active content uploaded through the generic file manager must never run
	// inline on the API origin. Images (including sanitized SVG) and PDFs remain
	// previewable; HTML/JS/XML are forced to download.
	if !forceDownload && !inlineSVG && isActiveContentType(contentType) {
		forceDownload = true
	}
	if forceDownload {
		header.Set("Content-Type", "application/octet-stream")
		name := strings.TrimSpace(downloadName)
		if name == "" {
			name = info.Name()
		}
		header.Set("Content-Disposition", contentDisposition(name))
	} else {
		header.Set("Content-Type", contentType)
	}
	// ServeContent provides Accept-Ranges, 206 Content-Range and 416 handling.
	http.ServeContent(c.Writer, c.Request, serveInfo.Name(), serveInfo.ModTime(), serveFile)
}

func isActiveContentType(contentType string) bool {
	contentType = strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	switch contentType {
	case "text/html", "application/xhtml+xml", "application/javascript",
		"text/javascript", "application/x-javascript", "application/xml",
		"text/xml":
		return true
	default:
		return false
	}
}

// writeFileNotFound mirrors FileServerUtil.outNotFund.
func writeFileNotFound(c *gin.Context) {
	body := "<!doctype html>" +
		"<title>404 Not Found</title>" +
		"<h1 style=\"text-align: center\">404 Not Found</h1>" +
		"<hr/><p style=\"text-align: center\">BomaosAdmin File Server</p>"
	c.Data(http.StatusNotFound, "text/html;charset=UTF-8", []byte(body))
}
