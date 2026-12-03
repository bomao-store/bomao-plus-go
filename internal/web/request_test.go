package web

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func testRequestContext(t *testing.T, host string) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest("GET", "http://"+host+"/api/file", nil)
	context.Request.Host = host
	return context
}

func TestPublicBaseURLIgnoresForwardedHostByDefault(t *testing.T) {
	context := testRequestContext(t, "internal:8081")
	context.Request.Header.Set("X-Forwarded-Host", "cdn.example.com")
	context.Request.Header.Set("X-Forwarded-Port", "443")
	context.Request.Header.Set("X-Forwarded-Proto", "https")
	if got := PublicBaseURL(context, false); got != "https://internal:8081" {
		t.Fatalf("PublicBaseURL = %q, want https://internal:8081", got)
	}
}

func TestPublicBaseURLHonoursForwardedHostWhenTrusted(t *testing.T) {
	context := testRequestContext(t, "internal:8081")
	context.Request.Header.Set("X-Forwarded-Host", "api.example.com")
	context.Request.Header.Set("X-Forwarded-Port", "443")
	context.Request.Header.Set("X-Forwarded-Proto", "https")
	if got := PublicBaseURL(context, true); got != "https://api.example.com:443" {
		t.Fatalf("PublicBaseURL = %q, want https://api.example.com:443", got)
	}
}

func TestPublicBaseURLKeepsForwardedPortInHost(t *testing.T) {
	context := testRequestContext(t, "internal:8081")
	context.Request.Header.Set("X-Forwarded-Host", "api.example.com:8443")
	context.Request.Header.Set("X-Forwarded-Port", "443")
	context.Request.Header.Set("X-Forwarded-Proto", "https")
	if got := PublicBaseURL(context, true); got != "https://api.example.com:8443" {
		t.Fatalf("PublicBaseURL = %q, want the host-provided port", got)
	}
}
