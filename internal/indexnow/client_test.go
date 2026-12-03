package indexnow

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bomaos-admin-api-go/internal/config"
)

func TestSubmitDomainForwardsHostAndSecret(t *testing.T) {
	var gotHost, gotForwardedHost, gotProto, gotSecret, gotBody string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHost = r.Host
		gotForwardedHost = r.Header.Get("X-Forwarded-Host")
		gotProto = r.Header.Get("X-Forwarded-Proto")
		gotSecret = r.Header.Get("x-indexnow-secret")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"host":"shop.example.com","submitted":3}}`))
	}))
	defer server.Close()

	svc := New(&config.Config{
		IndexNow: config.IndexNowConfig{
			StorefrontURL:         server.URL,
			Secret:                "test-secret",
			RequestTimeoutSeconds: 5,
		},
	}, nil, nil)

	submitted, err := svc.submitDomain(context.Background(), "shop.example.com")
	if err != nil {
		t.Fatalf("submitDomain returned error: %v", err)
	}
	if submitted != 3 {
		t.Fatalf("submitted = %d, want 3", submitted)
	}
	if gotHost != "shop.example.com" {
		t.Fatalf("Host = %q, want shop.example.com", gotHost)
	}
	if gotForwardedHost != "shop.example.com" {
		t.Fatalf("X-Forwarded-Host = %q, want shop.example.com", gotForwardedHost)
	}
	if gotProto != "https" {
		t.Fatalf("X-Forwarded-Proto = %q, want https", gotProto)
	}
	if gotSecret != "test-secret" {
		t.Fatalf("x-indexnow-secret = %q, want test-secret", gotSecret)
	}
	if strings.TrimSpace(gotBody) != "{}" {
		t.Fatalf("body = %q, want {}", gotBody)
	}
}

func TestSubmitDomainRejectsWrongHost(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"host":"main.example.com","submitted":3}}`))
	}))
	defer server.Close()

	svc := New(&config.Config{
		IndexNow: config.IndexNowConfig{
			StorefrontURL:         server.URL,
			Secret:                "test-secret",
			RequestTimeoutSeconds: 5,
		},
	}, nil, nil)

	_, err := svc.submitDomain(context.Background(), "shop.example.com")
	if err == nil {
		t.Fatal("expected a host mismatch error")
	}
	if !strings.Contains(err.Error(), "提交域名不匹配") {
		t.Fatalf("error = %v, want a host mismatch message", err)
	}
}

func TestSubmitDomainPropagatesStorefrontError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":401,"message":"Unauthorized"}`))
	}))
	defer server.Close()

	svc := New(&config.Config{
		IndexNow: config.IndexNowConfig{
			StorefrontURL:         server.URL,
			Secret:                "wrong-secret",
			RequestTimeoutSeconds: 5,
		},
	}, nil, nil)

	_, err := svc.submitDomain(context.Background(), "shop.example.com")
	if err == nil {
		t.Fatal("expected an error for a 401 response")
	}
	if !strings.Contains(err.Error(), "401") {
		t.Fatalf("error = %v, want it to mention HTTP 401", err)
	}
}
