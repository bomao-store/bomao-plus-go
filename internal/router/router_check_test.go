package router

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/handler"
)

type javaRoute struct {
	Method    string `json:"method"`
	Path      string `json:"path"`
	Authority string `json:"authority"`
	Access    string `json:"access"`
}

func normalizeJavaPath(path string) string {
	path = regexp.MustCompile(`\{([^}:]+):\.\+\}`).ReplaceAllString(path, ":$1")
	path = regexp.MustCompile(`\{([^}]+)\}`).ReplaceAllString(path, ":$1")
	return path
}

func loadJavaRoutes(t *testing.T) []javaRoute {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "java_routes.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read java routes: %v", err)
	}
	var routes []javaRoute
	if err := json.Unmarshal(data, &routes); err != nil {
		t.Fatalf("parse java routes: %v", err)
	}
	return routes
}

func TestRouteParity(t *testing.T) {
	javaRoutes := loadJavaRoutes(t)
	if len(javaRoutes) != 368 {
		t.Fatalf("expected 368 Java routes, got %d", len(javaRoutes))
	}
	goSpecs := generatedSpecs
	if len(goSpecs) != 368 {
		t.Fatalf("expected 368 Go specs, got %d", len(goSpecs))
	}
	type key struct{ method, path string }
	java := map[key]javaRoute{}
	for _, r := range javaRoutes {
		java[key{r.Method, normalizeJavaPath(r.Path)}] = r
	}
	seen := map[key]bool{}
	for _, spec := range goSpecs {
		k := key{spec.Method, spec.Path}
		if seen[k] {
			t.Fatalf("duplicate Go route %s %s", spec.Method, spec.Path)
		}
		seen[k] = true
		jr, ok := java[k]
		if !ok {
			t.Errorf("Go route not present in Java: %s %s (%s)", spec.Method, spec.Path, spec.HandlerKey)
			continue
		}
		expectedAuthority := jr.Authority
		if expectedAuthority == "none" {
			expectedAuthority = ""
		}
		if spec.Authority != expectedAuthority {
			t.Errorf("authority mismatch %s %s: go=%q java=%q", spec.Method, spec.Path, spec.Authority, expectedAuthority)
		}
		expectedAccess := AccessAuth
		switch jr.Access {
		case "public":
			expectedAccess = AccessPublic
		case "optional":
			expectedAccess = AccessOptional
		}
		if spec.Access != expectedAccess {
			t.Errorf("access mismatch %s %s: go=%v java=%s", spec.Method, spec.Path, spec.Access, jr.Access)
		}
		delete(java, k)
	}
	for k := range java {
		t.Errorf("Java route missing from Go: %s %s", k.method, k.path)
	}
}

func TestEngineBuildsEverySpec(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{}
	cfg.Server.Mode = gin.TestMode
	handler.ResetUnimplementedKeys()
	h := handler.New(nil, cfg)
	engine := New(cfg, nil, h)
	registered := map[string]bool{}
	for _, route := range engine.Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	if keys := handler.UnimplementedKeys(); len(keys) > 0 {
		t.Fatalf("routes without handlers: %v", keys)
	}
	for _, spec := range generatedSpecs {
		method := spec.Method
		if method == "ANY" {
			for _, m := range []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD"} {
				if !registered[m+" "+spec.Path] {
					t.Errorf("spec not registered: %s %s", m, spec.Path)
				}
			}
			continue
		}
		if !registered[method+" "+spec.Path] {
			t.Errorf("spec not registered: %s %s", method, spec.Path)
		}
	}
}
