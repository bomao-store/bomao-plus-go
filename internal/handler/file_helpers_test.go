package handler

import (
	"net/http"
	"testing"

	"bomaos-admin-api-go/internal/config"
)

func TestFileAPIBasePrefersFileBaseURL(t *testing.T) {
	cfg := &config.Config{}
	cfg.App.FileBaseURL = "https://api.example.com"
	handler := &Handler{Cfg: cfg}
	context, _ := testGinContext(http.MethodGet, "http://internal:8081/api/file")
	if got := handler.fileAPIBase(context); got != "https://api.example.com/api/file" {
		t.Fatalf("fileAPIBase = %q", got)
	}
}

func TestFileAPIBaseUsesForwardedHostWhenTrusted(t *testing.T) {
	cfg := &config.Config{}
	cfg.App.TrustProxyHeaders = true
	handler := &Handler{Cfg: cfg}
	context, _ := testGinContext(http.MethodGet, "http://internal:8081/api/file")
	context.Request.Header.Set("X-Forwarded-Host", "cdn.example.com")
	context.Request.Header.Set("X-Forwarded-Proto", "https")
	if got := handler.fileAPIBase(context); got != "https://cdn.example.com/api/file" {
		t.Fatalf("fileAPIBase = %q", got)
	}
}

func TestFileAPIBaseIgnoresForwardedHostWhenUntrusted(t *testing.T) {
	cfg := &config.Config{}
	handler := &Handler{Cfg: cfg}
	context, _ := testGinContext(http.MethodGet, "http://internal:8081/api/file")
	context.Request.Host = "internal:8081"
	context.Request.Header.Set("X-Forwarded-Host", "cdn.example.com")
	context.Request.Header.Set("X-Forwarded-Proto", "https")
	if got := handler.fileAPIBase(context); got != "https://internal:8081/api/file" {
		t.Fatalf("fileAPIBase = %q", got)
	}
}
