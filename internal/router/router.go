// Package router registers the full HTTP surface. The route list is generated
// from testdata/java_routes.json; handler resolution lives in resolve.go.
package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/adminui"
	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/handler"
	"bomaos-admin-api-go/internal/middleware"
	"bomaos-admin-api-go/internal/service"
	"bomaos-admin-api-go/internal/web"
)

func New(cfg *config.Config, svc *service.Service, h *handler.Handler) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)
	r := gin.New()
	r.Use(gin.Logger(), middleware.CORS(), middleware.Recovery(), h.FeatureGate())
	r.MaxMultipartMemory = 100 << 20
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) {
		if h.ServeFileFallback(c) {
			return
		}
		// Serve the embedded admin SPA for the UI routes. API paths and asset
		// lookups fall through so unknown endpoints still return JSON 404s.
		if adminui.Serve(c) {
			return
		}
		c.JSON(http.StatusNotFound, web.Result{Code: web.ResultErrorCode, Message: "请求资源不存在"})
	})
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusOK, web.Result{Code: web.ResultErrorCode, Message: "请求方式不正确", Error: "request method not supported"})
	})
	// The Java service exposed springdoc. Keep a minimal, non-sensitive
	// OpenAPI document for tooling; Swagger UI and Druid are intentionally not
	// migrated.
	r.GET("/v3/api-docs", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"openapi": "3.0.1",
			"info": gin.H{
				"title":   "Bomaos Admin API",
				"version": "1.0",
			},
			"components": gin.H{
				"securitySchemes": gin.H{
					"bearer": gin.H{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"},
				},
			},
			"paths": gin.H{},
		})
	})

	allSpecs := make([]RouteSpec, 0, len(generatedSpecs)+len(customSpecs)+len(resellerSpecs)+len(integrationSpecs)+len(indexnowSpecs))
	allSpecs = append(allSpecs, generatedSpecs...)
	allSpecs = append(allSpecs, customSpecs...)
	allSpecs = append(allSpecs, resellerSpecs...)
	allSpecs = append(allSpecs, integrationSpecs...)
	allSpecs = append(allSpecs, indexnowSpecs...)

	for _, spec := range allSpecs {
		spec := spec
		handlers := make([]gin.HandlerFunc, 0, 4)
		switch spec.Access {
		case AccessAuth:
			handlers = append(handlers, middleware.Auth(svc, cfg))
		case AccessOptional, AccessPublic:
			// Java's filters run on permitAll routes too, so public endpoints
			// still see a member principal for agent pricing.
			handlers = append(handlers, middleware.OptionalAuth(svc, cfg))
		}
		if spec.Authority != "" {
			handlers = append(handlers, middleware.RequireAuthority(spec.Authority))
		}
		if spec.OpLog {
			handlers = append(handlers, middleware.OperationLog(svc, middleware.OperationLogOptions{
				Module:      spec.Module,
				Description: spec.Description,
				Param:       spec.ParamLog,
				Result:      spec.ResultLog,
				JavaClass:   spec.JavaClass,
				JavaMethod:  spec.JavaMethod,
			}))
		}
		handlers = append(handlers, resolveHandler(h, spec))
		if spec.Method == "ANY" {
			r.Any(spec.Path, handlers...)
			continue
		}
		r.Handle(spec.Method, spec.Path, handlers...)
	}
	return r
}

// Specs returns a copy of the registered route specs, used by tests.
func Specs() []RouteSpec {
	result := make([]RouteSpec, len(generatedSpecs))
	copy(result, generatedSpecs)
	return result
}
