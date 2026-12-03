package integration

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
)

const (
	ConnectionStatusPending  = "pending"
	ConnectionStatusActive   = "active"
	ConnectionStatusDisabled = "disabled"

	ProcurementStatusPending           = "pending"
	ProcurementStatusSubmitting        = "submitting"
	ProcurementStatusAccepted          = "accepted"
	ProcurementStatusRejected          = "rejected"
	ProcurementStatusFailed            = "failed"
	ProcurementStatusFulfilled         = "fulfilled"
	ProcurementStatusCanceled          = "canceled"
	ProcurementStatusRefunded          = "refunded"
	ProcurementStatusPartiallyRefunded = "partially_refunded"
	ProcurementStatusRefundPending     = "refund_pending"

	ReconciliationTypeStatus = "status"
	ReconciliationTypeAmount = "amount"
	ReconciliationTypeFull   = "full"

	ReconciliationStatusPending   = "pending"
	ReconciliationStatusRunning   = "running"
	ReconciliationStatusCompleted = "completed"
	ReconciliationStatusFailed    = "failed"

	CredentialStatusPending  = "pending_review"
	CredentialStatusApproved = "approved"
	CredentialStatusRejected = "rejected"

	CallbackStatusPending = "pending"
	CallbackStatusSuccess = "success"
	CallbackStatusFailed  = "failed"
	CallbackStatusSkipped = "skipped"
)

// PickLocalizedText chooses a usable string from an upstream multi-language
// object. Chinese is preferred, then English, then the first non-empty string.
func PickLocalizedText(value map[string]any, fallback string) string {
	if len(value) == 0 {
		return fallback
	}
	for _, key := range []string{"zh-CN", "zh", "zh_CN", "en-US", "en", "en_US"} {
		if raw, ok := value[key]; ok {
			if text := strings.TrimSpace(fmt.Sprint(raw)); text != "" && text != "<nil>" {
				return text
			}
		}
	}
	for _, raw := range value {
		if text := strings.TrimSpace(fmt.Sprint(raw)); text != "" && text != "<nil>" {
			return text
		}
	}
	return fallback
}

// LocalizedTextFor builds the protocol title/description object.
func LocalizedTextFor(text string) LocalizedText {
	text = strings.TrimSpace(text)
	return LocalizedText{"zh-CN": text, "en-US": text}
}

// ParseRetryIntervals parses a JSON-like array such as "[30,60,300]".
func ParseRetryIntervals(raw string) []time.Duration {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	if raw == "" {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}
	intervals := make([]time.Duration, 0, 4)
	for _, part := range strings.Split(raw, ",") {
		seconds, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || seconds <= 0 {
			continue
		}
		intervals = append(intervals, time.Duration(seconds)*time.Second)
	}
	if len(intervals) == 0 {
		return []time.Duration{30 * time.Second, 60 * time.Second, 300 * time.Second}
	}
	return intervals
}

// NormalizeStock converts upstream's -1 (unlimited) to a large local inventory.
func NormalizeStock(stock int) int {
	if stock < 0 {
		return 999999
	}
	return stock
}

// IsOrderDelivered reports whether a local order has been fulfilled. bomaos
// keeps automatically delivered card orders at status=paid (1) with the card
// payload written to card_secret_info, while manual/procurement deliveries use
// status=delivered (3).
func IsOrderDelivered(order *model.Orders) bool {
	if order == nil {
		return false
	}
	status := model.IntValue(order.Status)
	if status == model.OrderStatusDelivered {
		return true
	}
	if status != model.OrderStatusPaid {
		return false
	}
	return model.IntValue(order.ShippingType) == 0 &&
		strings.TrimSpace(model.StringValue(order.CardSecretInfo)) != ""
}

// ProcureStatusConsistent mirrors dujiao-next's reconciliation window.
func ProcureStatusConsistent(localStatus, upstreamStatus string) bool {
	localStatus = strings.ToLower(strings.TrimSpace(localStatus))
	upstreamStatus = strings.ToLower(strings.TrimSpace(upstreamStatus))
	switch localStatus {
	case ProcurementStatusFulfilled:
		return upstreamStatus == "completed" || upstreamStatus == "delivered" ||
			upstreamStatus == "fulfilled" || upstreamStatus == "refunded" ||
			upstreamStatus == "partially_refunded"
	case ProcurementStatusCanceled:
		return upstreamStatus == "canceled" || upstreamStatus == "cancelled" ||
			upstreamStatus == "refunded" || upstreamStatus == "partially_refunded"
	case ProcurementStatusPending, ProcurementStatusSubmitting:
		return upstreamStatus == "pending" || upstreamStatus == "paid"
	case ProcurementStatusAccepted:
		return upstreamStatus == "paid" || upstreamStatus == "processing" ||
			upstreamStatus == "accepted" || upstreamStatus == "fulfilling"
	case ProcurementStatusFailed, ProcurementStatusRejected:
		return upstreamStatus == "failed" || upstreamStatus == "rejected"
	default:
		return localStatus == upstreamStatus
	}
}

// MapUpstreamStatus normalizes aliases returned by upstream sites.
func MapUpstreamStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "delivered", "completed", "fulfilled":
		return "delivered"
	case "canceled", "cancelled":
		return "canceled"
	case "refunded":
		return "refunded"
	case "partially_refunded":
		return "partially_refunded"
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}

// IsRetryableErrorCode decides whether a procurement submit may be retried.
func IsRetryableErrorCode(code string) bool {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "insufficient_balance", "payment_failed", "product_unavailable", "sku_unavailable",
		"invalid_request", "unauthorized", "forbidden", "duplicate_order", "product_out_of_stock":
		return false
	default:
		return true
	}
}

// MarshalJSONString serializes a value for TEXT columns.
func MarshalJSONString(value any) *string {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	text := string(data)
	return &text
}

// ParsePrice parses an upstream price string, returning zero on error.
func ParsePrice(raw string) decimal.Decimal {
	value, err := decimal.NewFromString(strings.TrimSpace(raw))
	if err != nil {
		return decimal.Zero
	}
	return value
}

// BuildCallbackURL returns the connection-specific callback URL, or derives
// one from the public API origin configured for this deployment.
func BuildCallbackURL(connectionCallback, publicAPIBase string) string {
	if value := strings.TrimSpace(connectionCallback); value != "" {
		return value
	}
	base := strings.TrimRight(strings.TrimSpace(publicAPIBase), "/")
	if base == "" {
		return ""
	}
	return base + "/api/v1/upstream/callback"
}

// ExtractOrderIDFromString is a small helper for numeric order ids.
func ExtractOrderIDFromString(raw string) int64 {
	value, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	return value
}
