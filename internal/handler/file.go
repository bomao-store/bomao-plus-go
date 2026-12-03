package handler

import (
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/storage"
)

// ServeFileFallback handles legacy GET /api/file/... requests whose name
// contains extra path separators and therefore does not match Gin's
// /:dir/:name route. Java used Spring's {name:.+} pattern.
func (h *Handler) ServeFileFallback(c *gin.Context) bool {
	if c.Request.Method != "GET" {
		return false
	}
	path := c.Request.URL.Path
	if handled := h.ServePreviewFallback(c); handled {
		return true
	}
	const downloadPrefix = "/api/file/download/"
	if strings.HasPrefix(path, downloadPrefix) {
		rest := strings.TrimPrefix(path, downloadPrefix)
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) < 2 || strings.TrimSpace(parts[1]) == "" {
			return false
		}
		fullPath, err := storage.SafeJoin(h.fileManager().UploadRoot(), parts[0], parts[1])
		if err != nil {
			writeFileNotFound(c)
			return true
		}
		h.serveFullFile(c, fullPath, true, "", false)
		return true
	}
	return false
}
