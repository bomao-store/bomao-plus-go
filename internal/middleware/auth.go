package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/security"
	"bomaos-admin-api-go/internal/service"
	"bomaos-admin-api-go/internal/web"
)

// Auth authenticates an administrator or member. Missing authentication on a
// protected route produces HTTP 200 with body code 401, matching Spring.
func Auth(svc *service.Service, cfg *config.Config) gin.HandlerFunc {
	return authenticate(svc, cfg, true)
}

// OptionalAuth is used by GET /api/file/**, which Spring permits at the URL
// layer while @PreAuthorize still runs for page/list.
func OptionalAuth(svc *service.Service, cfg *config.Config) gin.HandlerFunc {
	return authenticate(svc, cfg, false)
}

func authenticate(svc *service.Service, cfg *config.Config, required bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Member token sources: Token header, tg_access_token, then the
		// Authorization fallback used by the Java OrderTokenFilter.
		memberToken := security.OrderToken(c)
		if memberToken != "" {
			subject, expires, err := security.ParseToken(memberToken, cfg.App.OrderTokenKey)
			if err == nil {
				member, lookupErr := svc.GetMemberByEmail(subject.Username, subject.TenantID)
				if lookupErr != nil {
					abortAuth(c, web.BadCredentialsCode, web.BadCredentialsMsg, lookupErr.Error())
					return
				}
				if member == nil {
					abortAuth(c, web.BadCredentialsCode, web.BadCredentialsMsg, "Member not found")
					return
				}
				if member.State != nil && *member.State == 1 {
					abortAuth(c, web.UnauthorizedCode, "您已被封禁，请联系客服处理！", "")
					return
				}
				web.SetPrincipal(c, &web.Principal{Member: member})
				web.SetCurrentToken(c, memberToken)
				if minutesUntil(expires) < int64(cfg.App.TokenRefreshTime) {
					if refreshed, err := security.BuildToken(security.Subject{
						Username: subject.Username, TenantID: subject.TenantID,
					}, cfg.App.OrderTokenExpire, cfg.App.OrderTokenKey); err == nil {
						// Java writes the refreshed member token to the
						// Authorization response header, not Token.
						c.Header(web.TokenHeaderName, refreshed)
					}
				}
				c.Next()
				return
			}
			// An invalid/expired member token continues anonymously, exactly
			// like OrderTokenFilter; a protected route then returns 401.
		}

		adminToken := security.AccessToken(c)
		if adminToken != "" {
			subject, expires, err := security.ParseToken(adminToken, cfg.App.TokenKey)
			if err == nil {
				user, lookupErr := svc.GetUserByUsername(subject.Username, subject.TenantID)
				if lookupErr == nil && user != nil {
					web.SetPrincipal(c, &web.Principal{User: user})
					web.SetCurrentToken(c, adminToken)
					if minutesUntil(expires) < int64(cfg.App.TokenRefreshTime) {
						if refreshed, err := security.BuildToken(security.Subject{
							Username: subject.Username, TenantID: subject.TenantID,
						}, cfg.App.TokenExpireTime, cfg.App.TokenKey); err == nil {
							c.Header(web.TokenHeaderName, refreshed)
							tenant := user.TenantId
							svc.SaveLoginRecordAsync(model.StringValue(user.Username), model.LoginTypeRefresh, "", tenant, web.Metadata(c))
						}
					}
					c.Next()
					return
				}
			}
			// Invalid admin token also continues; Spring's entry point will
			// reject protected routes with 401.
		}

		if required {
			abortAuth(c, web.UnauthenticatedCode, web.UnauthenticatedMsg,
				"Full authentication is required to access this resource")
			return
		}
		c.Next()
	}
}

func minutesUntil(expires time.Time) int64 {
	if expires.IsZero() {
		return 1 << 30
	}
	return int64(time.Until(expires).Minutes())
}

func abortAuth(c *gin.Context, code int, message, detail string) {
	c.AbortWithStatusJSON(http.StatusOK, web.Result{Code: code, Message: message, Error: detail})
}
