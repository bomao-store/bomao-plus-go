package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/web"
)

// Recovery converts panics into the legacy error envelope.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic recovered", "path", c.Request.URL.Path,
					"panic", recovered, "stack", string(debug.Stack()))
				if !c.Writer.Written() {
					c.JSON(http.StatusOK, web.Result{
						Code: web.ResultErrorCode, Message: web.ResultErrorMsg,
						Error: fmt.Sprint(recovered),
					})
				}
				c.Abort()
			}
		}()
		c.Next()
	}
}
