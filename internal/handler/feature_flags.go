package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"bomaos-admin-api-go/internal/web"
)

type featureFlags struct {
	Reseller       bool
	APIIntegration bool
	Member         bool
	InviteRebate   bool
	CardExchange   bool
}

func storeFlagOn(value *int) bool {
	return value == nil || *value != 0
}

// featureFlags reads the global storefront switches. Missing settings or a
// failed query fall back to "enabled" so an infrastructure error never locks
// customers out of the store.
func (h *Handler) featureFlags() featureFlags {
	setting, err := h.storeSetting()
	if err != nil || setting == nil {
		return featureFlags{
			Reseller:       true,
			APIIntegration: true,
			Member:         true,
			InviteRebate:   true,
			CardExchange:   true,
		}
	}
	return featureFlags{
		Reseller:       storeFlagOn(setting.EnableReseller),
		APIIntegration: storeFlagOn(setting.EnableApiIntegration),
		Member:         storeFlagOn(setting.EnableMember),
		InviteRebate:   storeFlagOn(setting.EnableInviteRebate),
		CardExchange:   storeFlagOn(setting.EnableCardExchange),
	}
}

const (
	featureReseller       = "reseller"
	featureAPIIntegration = "api_integration"
	featureMember         = "member"
	featureInviteRebate   = "invite_rebate"
	featureCardExchange   = "card_exchange"
)

// gatedFeature maps storefront-only paths to their switch. Admin management
// endpoints are deliberately excluded so historical data stays manageable.
func gatedFeature(path string) string {
	path = strings.TrimSuffix(path, "/")
	switch {
	case strings.HasPrefix(path, "/api/reseller/") && !strings.HasPrefix(path, "/api/reseller/admin"):
		return featureReseller
	case strings.HasPrefix(path, "/api/integration/api-credential"),
		strings.HasPrefix(path, "/api/v1/upstream"):
		return featureAPIIntegration
	case path == "/api/marketing/agent-package/available",
		strings.HasPrefix(path, "/api/marketing/agent-package/getById"),
		path == "/api/income/agent-orders/create":
		return featureMember
	case path == "/api/member/rebate-record/my-page",
		path == "/api/member/member/invite-page",
		path == "/api/member/member/page-invite",
		path == "/api/member/withdraw-record/my-page",
		path == "/api/member/withdraw-record/createWithdraw",
		path == "/api/member/withdraw-record/transferMoney":
		return featureInviteRebate
	case path == "/api/marketing/voucher/exchange",
		path == "/api/system/main/captcha":
		return featureCardExchange
	}
	return ""
}

// FeatureGate rejects storefront feature endpoints when their global switch is
// off. Admin endpoints remain accessible.
func (h *Handler) FeatureGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		feature := gatedFeature(c.Request.URL.Path)
		if feature == "" {
			c.Next()
			return
		}
		flags := h.featureFlags()
		enabled := true
		switch feature {
		case featureReseller:
			enabled = flags.Reseller
		case featureAPIIntegration:
			enabled = flags.APIIntegration
		case featureMember:
			enabled = flags.Member
		case featureInviteRebate:
			enabled = flags.InviteRebate
		case featureCardExchange:
			enabled = flags.CardExchange
		}
		if enabled {
			c.Next()
			return
		}
		c.AbortWithStatusJSON(http.StatusForbidden, web.Result{
			Code:    web.ResultErrorCode,
			Message: "该功能已关闭",
		})
	}
}
