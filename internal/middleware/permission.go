package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/web"
)

// RequireAuthority reproduces @PreAuthorize("hasAuthority('...')").
func RequireAuthority(authority string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if web.HasAuthority(c, authority) {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusOK, web.Result{
			Code: web.UnauthorizedCode, Message: web.UnauthorizedMsg, Error: "Access Denied",
		})
	}
}
