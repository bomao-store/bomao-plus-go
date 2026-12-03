package handler

import (
	"log/slog"
	"sync"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/web"
)

var (
	unimplementedMu   sync.Mutex
	unimplementedKeys []string
)

// NotImplemented is a temporary explicit failure for routes whose domain
// handler has not been ported. The route-coverage test asserts that the list
// is empty after the router is built.
func (h *Handler) NotImplemented(key string) gin.HandlerFunc {
	unimplementedMu.Lock()
	unimplementedKeys = append(unimplementedKeys, key)
	unimplementedMu.Unlock()
	return func(c *gin.Context) {
		slog.Warn("handler not implemented", "route", key, "path", c.Request.URL.Path)
		web.WriteFail(c, "接口暂未实现")
	}
}

// UnimplementedKeys returns the handler keys that fell through to the
// placeholder. It is used by the router coverage test.
func UnimplementedKeys() []string {
	unimplementedMu.Lock()
	defer unimplementedMu.Unlock()
	result := make([]string, len(unimplementedKeys))
	copy(result, unimplementedKeys)
	return result
}

// ResetUnimplementedKeys is test-only setup.
func ResetUnimplementedKeys() {
	unimplementedMu.Lock()
	unimplementedKeys = nil
	unimplementedMu.Unlock()
}
