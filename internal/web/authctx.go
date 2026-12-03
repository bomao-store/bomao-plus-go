package web

import (
	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/model"
)

const (
	ctxPrincipalKey = "auth.principal"
	ctxTokenKey     = "auth.token"
)

// Principal holds the currently authenticated administrator or member.
type Principal struct {
	User   *model.User
	Member *model.Member
}

// SetPrincipal stores the authenticated principal on the Gin context.
func SetPrincipal(c *gin.Context, p *Principal) {
	c.Set(ctxPrincipalKey, p)
}

// GetPrincipal returns the authenticated principal, or nil.
func GetPrincipal(c *gin.Context) *Principal {
	v, ok := c.Get(ctxPrincipalKey)
	if !ok {
		return nil
	}
	p, _ := v.(*Principal)
	return p
}

func SetCurrentToken(c *gin.Context, token string) { c.Set(ctxTokenKey, token) }
func CurrentToken(c *gin.Context) string {
	v, _ := c.Get(ctxTokenKey)
	s, _ := v.(string)
	return s
}

func CurrentUser(c *gin.Context) *model.User {
	if p := GetPrincipal(c); p != nil {
		return p.User
	}
	return nil
}

func CurrentMember(c *gin.Context) *model.Member {
	if p := GetPrincipal(c); p != nil {
		return p.Member
	}
	return nil
}

func CurrentUserID(c *gin.Context) *int {
	if u := CurrentUser(c); u != nil {
		return &u.UserId
	}
	return nil
}

func CurrentMemberID(c *gin.Context) *int {
	if m := CurrentMember(c); m != nil {
		return &m.Id
	}
	return nil
}

// HasAuthority reports whether the current administrator owns the authority.
func HasAuthority(c *gin.Context, authority string) bool {
	u := CurrentUser(c)
	if u == nil {
		return false
	}
	for _, m := range u.Authorities {
		if m.Authority != nil && *m.Authority == authority {
			return true
		}
	}
	return false
}
