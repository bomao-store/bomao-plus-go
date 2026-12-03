package web

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DefaultTenantID mirrors config.default-tenant-id in the Java application.
const DefaultTenantID = 2

// IgnoredTenantTables mirrors TenantLineHandler#ignoreTable.
var IgnoredTenantTables = map[string]struct{}{
	"sys_tenant":          {},
	"sys_dictionary":      {},
	"sys_dictionary_data": {},
}

// TenantID returns the authenticated principal's tenant, or the configured
// default (2) for anonymous requests. This mirrors MybatisPlusConfig.
func TenantID(c *gin.Context) int {
	p := GetPrincipal(c)
	if p != nil {
		if p.User != nil && p.User.TenantId != nil {
			return *p.User.TenantId
		}
		if p.Member != nil && p.Member.TenantId != nil {
			return *p.Member.TenantId
		}
	}
	return DefaultTenantID
}

// ApplyTenant adds a tenant predicate to a query. The caller must skip this
// for tables in IgnoredTenantTables and for queries that explicitly opt out.
func ApplyTenant(db *gorm.DB, tenantID int) *gorm.DB {
	return db.Where("tenant_id = ?", tenantID)
}

// ApplyTenantColumn adds a qualified tenant predicate for a JOIN alias.
func ApplyTenantColumn(db *gorm.DB, column string, tenantID int) *gorm.DB {
	if !validIdentifier(column) {
		return db
	}
	return db.Where(column+" = ?", tenantID)
}

// FillTenant sets tenant_id on insert maps (the Java interceptor injects the
// column automatically for non-ignored tables).
func FillTenant(values map[string]any, tenantID int) map[string]any {
	if values == nil {
		values = map[string]any{}
	}
	if _, exists := values["tenant_id"]; !exists {
		values["tenant_id"] = tenantID
	}
	return values
}

// TenantOrDefault returns the request tenant, accepting an explicit default.
func TenantOrDefault(c *gin.Context, fallback int) int {
	if p := GetPrincipal(c); p != nil {
		if p.User != nil && p.User.TenantId != nil {
			return *p.User.TenantId
		}
		if p.Member != nil && p.Member.TenantId != nil {
			return *p.Member.TenantId
		}
	}
	return fallback
}
