package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/handler"
)

func testEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	cfg.Server.Mode = gin.TestMode
	cfg.App.DefaultTenantID = 2
	return New(cfg, nil, handler.New(nil, cfg))
}

func TestCaptchaEndpoint(t *testing.T) {
	engine := testEngine(t)
	req := httptest.NewRequest(http.MethodGet, "/api/captcha", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body struct {
		Code int `json:"code"`
		Data struct {
			Base64 string  `json:"base64"`
			Text   *string `json:"text"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json: %v body=%s", err, rec.Body.String())
	}
	if body.Code != 0 || !strings.HasPrefix(body.Data.Base64, "data:image/png;base64,") {
		t.Fatalf("unexpected body %#v", body)
	}
	if body.Data.Text == nil || len(*body.Data.Text) != 5 {
		t.Fatalf("text = %v", body.Data.Text)
	}
}

func TestUnknownRouteIs404(t *testing.T) {
	engine := testEngine(t)
	req := httptest.NewRequest(http.MethodGet, "/api/definitely-not-a-route", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "请求资源不存在") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestWrongMethodUsesLegacyEnvelope(t *testing.T) {
	engine := testEngine(t)
	req := httptest.NewRequest(http.MethodPost, "/api/captcha", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "请求方式不正确") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestOpenAPIStub(t *testing.T) {
	engine := testEngine(t)
	req := httptest.NewRequest(http.MethodGet, "/v3/api-docs", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "openapi") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
