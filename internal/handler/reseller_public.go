package handler

import (
	"errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// ResellerPublicSitePayload is consumed by the storefront on every request to
// decide whether the current host is a white-label reseller site.
type ResellerPublicSitePayload struct {
	Enabled             bool    `json:"enabled"`
	Resolved            bool    `json:"resolved"`
	Available           bool    `json:"available"`
	Reason              string  `json:"reason,omitempty"`
	Host                string  `json:"host"`
	ResellerId          int     `json:"resellerId,omitempty"`
	PrimaryDomain       string  `json:"primaryDomain,omitempty"`
	SiteName            *string `json:"siteName,omitempty"`
	Logo                *string `json:"logo,omitempty"`
	Favicon             *string `json:"favicon,omitempty"`
	AnnouncementEnabled *int    `json:"announcementEnabled,omitempty"`
	AnnouncementTitle   *string `json:"announcementTitle,omitempty"`
	AnnouncementContent *string `json:"announcementContent,omitempty"`
	UrgentMessage       *string `json:"urgentMessage,omitempty"`
	SeoKeywords         *string `json:"seoKeywords,omitempty"`
	SeoDescription      *string `json:"seoDescription,omitempty"`
	Introduction        *string `json:"introduction,omitempty"`
	SupportConfig       *string `json:"supportConfig,omitempty"`
	WorkTimeConfig      *string `json:"workTimeConfig,omitempty"`
	FooterLinks         *string `json:"footerLinks,omitempty"`
	NavConfig           *string `json:"navConfig,omitempty"`
	ThemeColor          *string `json:"themeColor,omitempty"`
	StoreServiceConfig  *string `json:"storeServiceConfig,omitempty"`
}

// ResellerPublicSite implements GET /api/reseller/public/site.
func (h *Handler) ResellerPublicSite(c *gin.Context) {
	host := h.requestSiteHost(c)
	payload := ResellerPublicSitePayload{Host: host}
	if h.Cfg == nil || !h.Cfg.Reseller.Enabled {
		payload.Enabled = false
		web.WriteOK(c, payload)
		return
	}
	payload.Enabled = true
	if host == "" || h.isMainResellerHost(host) {
		payload.Available = true
		web.WriteOK(c, payload)
		return
	}
	tenant := web.TenantOrDefault(c, 2)
	var domain model.ResellerDomain
	err := h.Svc.Store.DB.Where(`domain = ? AND status = ? AND verification_status = ? AND deleted = 0 AND tenant_id = ?`,
		host, resellerDomainActive, resellerVerifyVerified, tenant).Take(&domain).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// An unknown host behaves like the main site. The storefront still
		// renders, which avoids taking a misconfigured DNS record offline.
		payload.Available = true
		web.WriteOK(c, payload)
		return
	}
	if err != nil {
		web.RespondError(c, err)
		return
	}
	payload.Resolved = true
	payload.ResellerId = domain.ResellerId
	payload.PrimaryDomain = domain.Domain
	profile, err := h.resellerProfileByID(domain.ResellerId)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if profile == nil || model.StringValue(profile.Status) != resellerProfileActive {
		payload.Available = false
		payload.Reason = "reseller_inactive"
		web.WriteOK(c, payload)
		return
	}
	payload.Available = true
	var primary model.ResellerDomain
	if err := h.Svc.Store.DB.Where("reseller_id = ? AND is_primary = 1 AND status = ? AND verification_status = ? AND deleted = 0",
		domain.ResellerId, resellerDomainActive, resellerVerifyVerified).
		Order("id ASC").Take(&primary).Error; err == nil {
		payload.PrimaryDomain = primary.Domain
	}
	site, err := h.resellerSiteConfig(domain.ResellerId)
	if err != nil {
		web.RespondError(c, err)
		return
	}
	if site != nil {
		payload.SiteName = site.SiteName
		payload.Logo = site.Logo
		payload.Favicon = site.Favicon
		payload.AnnouncementEnabled = site.AnnouncementEnabled
		payload.AnnouncementTitle = site.AnnouncementTitle
		payload.AnnouncementContent = site.AnnouncementContent
		payload.UrgentMessage = site.UrgentMessage
		payload.SeoKeywords = site.SeoKeywords
		payload.SeoDescription = site.SeoDescription
		payload.Introduction = site.Introduction
		payload.SupportConfig = site.SupportConfig
		payload.WorkTimeConfig = site.WorkTimeConfig
		payload.FooterLinks = site.FooterLinks
		payload.NavConfig = site.NavConfig
		payload.ThemeColor = site.ThemeColor
		payload.StoreServiceConfig = site.StoreServiceConfig
	}
	web.WriteOK(c, payload)
}
