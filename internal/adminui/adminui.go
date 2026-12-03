// Package adminui serves the embedded admin SPA. The Vite build output lives
// in internal/adminui/dist and is refreshed with `make sync-admin` before a
// release build, so a single Go binary can host both the admin UI and the API.
package adminui

import (
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed dist
var embedded embed.FS

var (
	assets    fs.FS
	indexHTML []byte
)

func init() {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		return
	}
	assets = sub
	if data, err := fs.ReadFile(sub, "index.html"); err == nil {
		indexHTML = data
	}
}

// Available reports whether an admin build is embedded.
func Available() bool {
	return assets != nil && len(indexHTML) > 0
}

// Serve handles the admin SPA. It returns true when the request was handled.
// API routes and non-page requests fall through to the caller.
func Serve(c *gin.Context) bool {
	if !Available() {
		return false
	}
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		return false
	}

	requestPath := c.Request.URL.Path
	if requestPath == "" || requestPath == "/" {
		serveIndex(c)
		return true
	}
	if requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") {
		return false
	}

	name := strings.TrimPrefix(path.Clean("/"+requestPath), "/")
	if name == "" || name == "." {
		serveIndex(c)
		return true
	}
	if info, err := fs.Stat(assets, name); err == nil && !info.IsDir() {
		serveFile(c, name)
		return true
	}

	// Missing files under asset directories must stay 404 instead of returning
	// the SPA shell.
	if looksLikeAsset(requestPath) {
		return false
	}
	if strings.Contains(c.GetHeader("Accept"), "text/html") {
		serveIndex(c)
		return true
	}
	return false
}

func serveIndex(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
}

func serveFile(c *gin.Context, name string) {
	data, err := fs.ReadFile(assets, name)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	switch {
	case name == "index.html":
		c.Header("Cache-Control", "no-cache")
	case strings.HasPrefix(name, "assets/"):
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	default:
		c.Header("Cache-Control", "public, max-age=86400")
	}
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Data(http.StatusOK, contentType, data)
}

// looksLikeAsset covers Vite chunks and the static directories referenced by
// the admin index (tinymce/tmap), plus any path with a file extension.
func looksLikeAsset(requestPath string) bool {
	if strings.HasPrefix(requestPath, "/assets/") ||
		strings.HasPrefix(requestPath, "/tinymce/") ||
		strings.HasPrefix(requestPath, "/tmap/") {
		return true
	}
	return path.Ext(requestPath) != ""
}
