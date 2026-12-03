package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
)

const callbackSignaturePath = "/api/v1/upstream/callback"

var callbackRetryDelays = []time.Duration{
	30 * time.Second, 60 * time.Second, 120 * time.Second, 300 * time.Second,
}

// CreateDownstreamRefTx stores the downstream idempotency key and callback URL.
func (s *Service) CreateDownstreamRefTx(tx *gorm.DB, credentialID int, orderID, downstreamOrderNo,
	callbackURL, traceID string, tenantID int) (*model.DownstreamOrderRef, error) {
	if tx == nil || credentialID <= 0 || strings.TrimSpace(orderID) == "" {
		return nil, errors.New("invalid downstream reference")
	}
	if strings.TrimSpace(downstreamOrderNo) == "" {
		downstreamOrderNo = orderID
	}
	if callbackURL != "" {
		if err := validateCallbackURL(callbackURL); err != nil {
			return nil, err
		}
	}
	now := model.Now()
	ref := &model.DownstreamOrderRef{
		CredentialId:      credentialID,
		OrderId:           orderID,
		DownstreamOrderNo: downstreamOrderNo,
		CallbackUrl:       webPtr(strings.TrimSpace(callbackURL)),
		TraceId:           webPtr(strings.TrimSpace(traceID)),
		CallbackStatus:    CallbackStatusPending,
		CallbackAttempts:  webPtr(0),
		NextRetryAt:       now,
		TenantId:          webPtr(tenantID),
		CreateTime:        now,
		UpdateTime:        now,
		Deleted:           webPtr(0),
	}
	if err := tx.Table("sys_downstream_order_ref").Create(ref).Error; err != nil {
		return nil, err
	}
	return ref, nil
}

func (s *Service) FindDownstreamRef(credentialID int, downstreamOrderNo string) (*model.DownstreamOrderRef, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var ref model.DownstreamOrderRef
	err := s.DB.Where("credential_id = ? AND downstream_order_no = ? AND deleted = 0",
		credentialID, downstreamOrderNo).Take(&ref).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

func (s *Service) FindDownstreamRefByOrder(orderID string) (*model.DownstreamOrderRef, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var ref model.DownstreamOrderRef
	err := s.DB.Where("order_id = ? AND deleted = 0", orderID).Take(&ref).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ref, nil
}

// DueCallbackIDs returns callback references that should be attempted.
func (s *Service) DueCallbackIDs(limit int) []int {
	ids := make([]int, 0)
	now := model.Now()
	_ = s.DB.Table("sys_downstream_order_ref").
		Where("deleted = 0 AND callback_status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)",
			CallbackStatusPending, now).
		Order("id ASC").Limit(limit).Pluck("id", &ids).Error
	return ids
}

// SendDownstreamCallback sends one signed callback. Delivery is idempotent.
func (s *Service) SendDownstreamCallback(ctx context.Context, refID int) error {
	if err := s.available(); err != nil {
		return err
	}
	var ref model.DownstreamOrderRef
	if err := s.DB.Where("id = ? AND deleted = 0", refID).Take(&ref).Error; err != nil {
		return nil
	}
	if ref.CallbackStatus != CallbackStatusPending {
		return nil
	}
	callbackURL := model.StringValue(ref.CallbackUrl)
	if strings.TrimSpace(callbackURL) == "" {
		_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", ref.Id).
			Updates(map[string]any{"callback_status": CallbackStatusSkipped, "update_time": model.Now()}).Error
		return nil
	}
	if err := validateCallbackURL(callbackURL); err != nil {
		_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", ref.Id).
			Updates(map[string]any{
				"callback_status": CallbackStatusFailed,
				"last_error":      err.Error(),
				"update_time":     model.Now(),
			}).Error
		return nil
	}
	var credential model.ApiCredential
	if err := s.DB.Where("id = ? AND deleted = 0", ref.CredentialId).Take(&credential).Error; err != nil {
		// The credential was deleted; keep the ref pending would make the worker
		// retry it forever. Mark it failed instead.
		s.failCallbackRef(&ref, "api credential no longer exists")
		return nil
	}
	if credential.Status != CredentialStatusApproved || model.IntValue(credential.IsActive) != 1 {
		s.failCallbackRef(&ref, "api credential is not active")
		return nil
	}
	var member model.Member
	if err := s.DB.Where("id = ? AND deleted = 0 AND state = 0", credential.MemberId).Take(&member).Error; err != nil {
		s.failCallbackRef(&ref, "member is not active")
		return nil
	}
	var order model.Orders
	if err := s.DB.Where("order_id = ?", ref.OrderId).Take(&order).Error; err != nil {
		s.failCallbackRef(&ref, "order no longer exists")
		return nil
	}
	status := model.IntValue(order.Status)
	delivered := IsOrderDelivered(&order)
	payloadStatus := ""
	event := "order.status_changed"
	if delivered {
		payloadStatus = "delivered"
		event = "order.fulfilled"
	} else {
		switch status {
		case model.OrderStatusRefunded:
			payloadStatus = "refunded"
			event = "order.refunded"
		case model.OrderStatusPartlyRefund:
			payloadStatus = "partially_refunded"
			event = "order.partially_refunded"
		case model.OrderStatusPaid, model.OrderStatusManual:
			// Not terminal yet; check again later without consuming a retry
			// slot. Order state changes call WakeDownstreamCallback to make
			// the ref due immediately, so a longer interval avoids churn.
			s.scheduleCallback(&ref, 5*time.Minute)
			return nil
		default:
			s.scheduleCallback(&ref, 5*time.Minute)
			return nil
		}
	}
	payload := CallbackPayload{
		Event:             event,
		OrderID:           ExtractOrderIDFromString(order.OrderId),
		OrderNo:           order.OrderId,
		DownstreamOrderNo: ref.DownstreamOrderNo,
		Status:            payloadStatus,
		Timestamp:         time.Now().Unix(),
	}
	if delivered {
		secretInfo := model.StringValue(order.CardSecretInfo)
		var deliveredAt *time.Time
		if order.UpdateTime != nil {
			value := order.UpdateTime.Time
			deliveredAt = &value
		}
		payload.Fulfillment = &CallbackFulfillment{
			Type:         "auto",
			Status:       "delivered",
			Payload:      secretInfo,
			DeliveryData: LocalizedText{"payload": secretInfo},
			DeliveredAt:  deliveredAt,
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		s.failCallbackRef(&ref, "failed to encode callback payload: "+err.Error())
		return nil
	}
	secret, err := s.DecryptCredentialSecret(&credential)
	if err != nil {
		s.failCallbackRef(&ref, "failed to decrypt credential secret: "+err.Error())
		return nil
	}
	signature := Sign(secret, http.MethodPost, callbackSignaturePath, payload.Timestamp, body)
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, callbackURL, bytes.NewReader(body))
	if err != nil {
		s.failCallbackRef(&ref, "invalid callback request: "+err.Error())
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(HeaderApiKey, credential.ApiKey)
	req.Header.Set(HeaderTimestamp, fmt.Sprintf("%d", payload.Timestamp))
	req.Header.Set(HeaderSignature, signature)
	client := &http.Client{
		Timeout: 15 * time.Second,
		// Never follow redirects: a downstream could otherwise redirect the
		// signed callback to an internal address (SSRF).
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		s.callbackFailed(&ref, err.Error())
		return nil
	}
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	var result struct {
		OK bool `json:"ok"`
	}
	if resp.StatusCode == http.StatusOK && json.Unmarshal(respBody, &result) == nil && result.OK {
		now := model.Now()
		_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", ref.Id).
			Updates(map[string]any{
				"callback_status": CallbackStatusSuccess,
				"last_error":      "",
				"update_time":     now,
			}).Error
		return nil
	}
	s.callbackFailed(&ref, fmt.Sprintf("callback returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody))))
	return nil
}

func (s *Service) failCallbackRef(ref *model.DownstreamOrderRef, message string) {
	if ref == nil {
		return
	}
	_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", ref.Id).
		Updates(map[string]any{
			"callback_status": CallbackStatusFailed,
			"last_error":      message,
			"update_time":     model.Now(),
		}).Error
}

func (s *Service) scheduleCallback(ref *model.DownstreamOrderRef, delay time.Duration) {
	now := model.Now()
	_ = s.DB.Table("sys_downstream_order_ref").Where("id = ? AND callback_status = ?", ref.Id, CallbackStatusPending).
		Updates(map[string]any{"next_retry_at": now.Add(delay), "update_time": now}).Error
}

func (s *Service) callbackFailed(ref *model.DownstreamOrderRef, message string) {
	now := model.Now()
	attempts := model.IntValue(ref.CallbackAttempts) + 1
	status := CallbackStatusPending
	var nextRetry time.Time
	if attempts >= 5 {
		status = CallbackStatusFailed
	} else {
		index := attempts - 1
		if index >= len(callbackRetryDelays) {
			index = len(callbackRetryDelays) - 1
		}
		nextRetry = now.Add(callbackRetryDelays[index])
	}
	updates := map[string]any{
		"callback_attempts": attempts,
		"callback_status":   status,
		"last_error":        message,
		"update_time":       now,
	}
	if !nextRetry.IsZero() {
		updates["next_retry_at"] = nextRetry
	}
	_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", ref.Id).Updates(updates).Error
}

// WakeDownstreamCallback makes pending callbacks for an order due immediately.
// It is called when the local order reaches a terminal or new state so that
// downstream sites do not have to wait for the regular poll interval.
func (s *Service) WakeDownstreamCallback(orderID string) {
	if s == nil || s.DB == nil || strings.TrimSpace(orderID) == "" {
		return
	}
	now := model.Now()
	_ = s.DB.Table("sys_downstream_order_ref").
		Where("order_id = ? AND deleted = 0 AND callback_status = ?", orderID, CallbackStatusPending).
		Updates(map[string]any{"next_retry_at": now, "update_time": now}).Error
}

// MarkCallbackSkipped is used when an API order has no callback URL.
func (s *Service) MarkCallbackSkipped(refID int) {
	_ = s.DB.Table("sys_downstream_order_ref").Where("id = ?", refID).
		Updates(map[string]any{"callback_status": CallbackStatusSkipped, "update_time": model.Now()}).Error
}

// ValidateCallbackURL is the exported form used by the upstream order API to
// reject unsafe callback targets before creating an order.
func ValidateCallbackURL(raw string) error { return validateCallbackURL(raw) }

// validateCallbackURL blocks localhost/private network targets.
func validateCallbackURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if len(raw) > 500 {
		return errors.New("回调地址不能超过 500 个字符")
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return errors.New("回调地址必须是合法的 http/https URL")
	}
	host := parsed.Hostname()
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "0.0.0.0" {
		return errors.New("回调地址不能指向本机")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return errors.New("回调地址不能指向内网地址")
		}
	}
	return nil
}
