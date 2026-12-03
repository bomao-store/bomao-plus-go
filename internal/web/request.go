package web

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"
)

// ClientIP resolves the originating address, honouring the common proxy
// headers used by the original ServletUtil.getClientIP.
func ClientIP(c *gin.Context) string {
	for _, header := range []string{"X-Forwarded-For", "X-Real-IP", "Proxy-Client-IP",
		"WL-Proxy-Client-IP", "HTTP_CLIENT_IP", "HTTP_X_FORWARDED_FOR"} {
		value := strings.TrimSpace(c.GetHeader(header))
		if value == "" || strings.EqualFold(value, "unknown") {
			continue
		}
		if idx := strings.Index(value, ","); idx >= 0 {
			value = value[:idx]
		}
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err == nil {
		return host
	}
	return c.Request.RemoteAddr
}

// RequestBaseURL returns scheme://host, matching request.getRequestURL minus
// a controller suffix. Forwarded host headers are intentionally ignored here;
// use PublicBaseURL when the URL will be persisted or shown to a browser.
func RequestBaseURL(c *gin.Context) string {
	return PublicBaseURL(c, false)
}

// PublicBaseURL returns scheme://host. X-Forwarded-Proto is always honoured;
// X-Forwarded-Host and X-Forwarded-Port are only honoured when trustForwarded
// is true, because clients can spoof them unless a reverse proxy overwrites
// them.
func PublicBaseURL(c *gin.Context, trustForwarded bool) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if forwarded := firstForwardedValue(c.GetHeader("X-Forwarded-Proto")); forwarded != "" {
		if strings.EqualFold(forwarded, "http") || strings.EqualFold(forwarded, "https") {
			scheme = strings.ToLower(forwarded)
		}
	}
	host := strings.TrimSpace(c.Request.Host)
	if trustForwarded {
		if forwarded := firstForwardedValue(c.GetHeader("X-Forwarded-Host")); forwarded != "" {
			host = forwarded
		}
		if port := firstForwardedValue(c.GetHeader("X-Forwarded-Port")); port != "" && !hasPort(host) {
			host = host + ":" + port
		}
	}
	if host == "" {
		host = "localhost"
	}
	return scheme + "://" + host
}

func firstForwardedValue(value string) string {
	if idx := strings.Index(value, ","); idx >= 0 {
		value = value[:idx]
	}
	value = strings.TrimSpace(value)
	if value == "" || strings.EqualFold(value, "unknown") {
		return ""
	}
	return value
}

func hasPort(host string) bool {
	if strings.HasPrefix(host, "[") {
		if idx := strings.LastIndex(host, "]"); idx >= 0 {
			return strings.HasPrefix(host[idx+1:], ":")
		}
	}
	// A single colon is a host:port; multiple colons indicate an unbracketed
	// IPv6 address, which should not have a port appended.
	return strings.Count(host, ":") == 1
}

type UserAgentInfo struct {
	OS      string
	Device  string
	Browser string
}

// ParseUserAgent provides a lightweight approximation of Hutool's parser; the
// fields are informational only and stored in the audit logs.
func ParseUserAgent(ua string) UserAgentInfo {
	lower := strings.ToLower(ua)
	info := UserAgentInfo{OS: "Unknown", Device: "Unknown", Browser: "Unknown"}
	switch {
	case strings.Contains(lower, "iphone"):
		info.OS, info.Device = "iOS", "iPhone"
	case strings.Contains(lower, "ipad"):
		info.OS, info.Device = "iOS", "iPad"
	case strings.Contains(lower, "android"):
		info.OS = "Android"
		info.Device = "Android"
	case strings.Contains(lower, "windows"):
		info.OS, info.Device = "Windows", "PC"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		info.OS, info.Device = "Mac OS X", "Mac"
	case strings.Contains(lower, "harmony"):
		info.OS, info.Device = "HarmonyOS", "HarmonyOS"
	case strings.Contains(lower, "linux"):
		info.OS, info.Device = "Linux", "PC"
	}
	switch {
	case strings.Contains(lower, "micromessenger"):
		info.Browser = "WeChat"
	case strings.Contains(lower, "edg/"):
		info.Browser = "Edge"
	case strings.Contains(lower, "chrome/"):
		info.Browser = "Chrome"
	case strings.Contains(lower, "firefox/"):
		info.Browser = "Firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome/"):
		info.Browser = "Safari"
	case strings.Contains(lower, "okhttp"):
		info.Browser = "OkHttp"
	case strings.Contains(lower, "dart"):
		info.Browser = "Dart"
	}
	return info
}

// RequestMetadata captures the audit fields for a request.
type RequestMetadata struct {
	IP      string
	OS      string
	Device  string
	Browser string
}

func Metadata(c *gin.Context) RequestMetadata {
	ua := ParseUserAgent(c.GetHeader("User-Agent"))
	return RequestMetadata{IP: ClientIP(c), OS: ua.OS, Device: ua.Device, Browser: ua.Browser}
}

// SchemeHost returns the base URL for the current request.
func SchemeHost(c *gin.Context) string { return RequestBaseURL(c) }
