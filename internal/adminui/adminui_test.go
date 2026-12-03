package adminui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func testEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.NoRoute(func(c *gin.Context) {
		if Serve(c) {
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"code": 1, "message": "not found"})
	})
	return engine
}

func TestServeEmbeddedAdmin(t *testing.T) {
	if !Available() {
		t.Fatal("admin build is not embedded; run make sync-admin")
	}
	engine := testEngine()

	t.Run("root serves index", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "<!doctype html>") {
			t.Fatal("root did not return the admin index.html")
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Fatalf("Cache-Control = %q, want no-cache", got)
		}
	})

	t.Run("spa route falls back to index", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/settings/indexnow", nil)
		req.Header.Set("Accept", "text/html,application/xhtml+xml")
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<!doctype html>") {
			t.Fatalf("status = %d, want the index.html fallback", rec.Code)
		}
	})

	t.Run("api paths are not swallowed", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil)
		req.Header.Set("Accept", "text/html")
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
		if strings.Contains(rec.Body.String(), "<!doctype html>") {
			t.Fatal("api path returned the admin index")
		}
	})

	t.Run("missing asset is not the spa shell", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil)
		req.Header.Set("Accept", "text/html")
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})
}
