package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
)

// CreateProcurementTx inserts a pending procurement order inside the payment
// transaction. It is idempotent per local order.
func (s *Service) CreateProcurementTx(tx *gorm.DB, order *model.Orders,
	mapping *model.ProductMapping, skuMapping *model.SkuMapping, tenantID int) (*model.ProcurementOrder, error) {
	if tx == nil || order == nil || mapping == nil || skuMapping == nil {
		return nil, errors.New("invalid procurement input")
	}
	var existing model.ProcurementOrder
	err := tx.Where("local_order_id = ? AND deleted = 0", order.OrderId).Take(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	now := model.Now()
	proc := &model.ProcurementOrder{
		ConnectionId:     mapping.ConnectionId,
		LocalOrderId:     order.OrderId,
		LocalOrderNo:     order.OrderId,
		Status:           ProcurementStatusPending,
		UpstreamAmount:   webPtr(decimal.Zero),
		UpstreamCurrency: webPtr(""),
		LocalSellAmount:  order.TotalAmount,
		Currency:         webPtr("CNY"),
		RetryCount:       webPtr(0),
		NextRetryAt:      now,
		TraceId:          webPtr("proc_" + RandomToken(12)),
		TenantId:         webPtr(tenantID),
		CreateTime:       now,
		UpdateTime:       now,
		Deleted:          webPtr(0),
	}
	if err := tx.Table("sys_procurement_order").Create(proc).Error; err != nil {
		return nil, err
	}
	return proc, nil
}

// SubmitProcurement claims a pending/failed order and submits it upstream.
func (s *Service) SubmitProcurement(ctx context.Context, id int) error {
	if err := s.available(); err != nil {
		return err
	}
	var proc model.ProcurementOrder
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&proc).Error; err != nil {
		return nil
	}
	if proc.Status != ProcurementStatusPending && proc.Status != ProcurementStatusFailed {
		return nil
	}
	claimed, err := s.transition(id, []string{proc.Status}, ProcurementStatusSubmitting, map[string]any{
		"update_time": model.Now(),
	})
	if err != nil || !claimed {
		return err
	}
	conn, err := s.GetConnection(proc.ConnectionId)
	if err != nil || conn == nil || conn.Status == ConnectionStatusDisabled {
		s.finishSubmitFailure(&proc, conn, "连接不存在或已停用", false)
		return nil
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		s.finishSubmitFailure(&proc, conn, "连接密钥解密失败: "+err.Error(), false)
		return nil
	}
	var order model.Orders
	if err := s.DB.Where("order_id = ?", proc.LocalOrderId).Take(&order).Error; err != nil {
		s.finishSubmitFailure(&proc, conn, "本地订单不存在", false)
		return nil
	}
	status := model.IntValue(order.Status)
	if status == model.OrderStatusRefunded || status == model.OrderStatusPartlyRefund {
		s.transition(id, []string{ProcurementStatusSubmitting}, ProcurementStatusCanceled, map[string]any{
			"error_message": "本地订单已退款", "update_time": model.Now(),
		})
		return nil
	}
	if status == model.OrderStatusUnpaid || status == model.OrderStatusDelivered {
		s.finishSubmitFailure(&proc, conn, "本地订单状态不允许采购", false)
		return nil
	}
	mapping, skuMapping, err := s.FindMappingForOrder(model.IntValue(order.ProductId), model.IntValue(order.SkuId))
	if err != nil || mapping == nil || skuMapping == nil {
		s.finishSubmitFailure(&proc, conn, "商品映射不存在", false)
		return nil
	}
	request := CreateOrderReq{
		SKUID:             skuMapping.UpstreamSkuId,
		Quantity:          model.IntValue(order.Number),
		DownstreamOrderNo: order.OrderId,
		TraceID:           model.StringValue(proc.TraceId),
		CallbackURL:       s.CallbackURLFor(conn),
		ManualFormData:    parseManualForm(order.AttachInfo),
	}
	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	resp, err := client.CreateOrder(reqCtx, request)
	if err != nil {
		s.finishSubmitFailure(&proc, conn, "上游请求失败: "+err.Error(), true)
		return nil
	}
	if resp == nil || !resp.OK {
		code, message := "", "上游拒绝采购"
		if resp != nil {
			code = resp.ErrorCode
			if resp.ErrorMessage != "" {
				message = resp.ErrorMessage
			} else if code != "" {
				message = code
			}
		}
		s.finishSubmitFailure(&proc, conn, message, IsRetryableErrorCode(code))
		return nil
	}
	now := model.Now()
	updates := map[string]any{
		"upstream_order_id": resp.OrderID,
		"upstream_order_no": resp.OrderNo,
		"upstream_amount":   ParsePrice(resp.Amount).Round(2),
		"upstream_currency": resp.Currency,
		"error_message":     "",
		"retry_count":       0,
		"next_retry_at":     now.Add(30 * time.Second),
		"update_time":       now,
	}
	accepted, err := s.transition(id, []string{ProcurementStatusSubmitting}, ProcurementStatusAccepted, updates)
	if err != nil {
		return err
	}
	if !accepted {
		// The callback may have already advanced the order; record the upstream
		// identifiers without changing the terminal status.
		var current model.ProcurementOrder
		if err := s.DB.Where("id = ?", id).Take(&current).Error; err == nil {
			_ = s.DB.Table("sys_procurement_order").Where("id = ?", id).Updates(map[string]any{
				"upstream_order_id": resp.OrderID,
				"upstream_order_no": resp.OrderNo,
				"upstream_amount":   ParsePrice(resp.Amount).Round(2),
				"upstream_currency": resp.Currency,
				"update_time":       now,
			}).Error
		}
		return nil
	}
	_ = s.DB.Table("sys_orders").Where("order_id = ? AND status IN (?, ?)",
		order.OrderId, model.OrderStatusPaid, model.OrderStatusManual).
		Updates(map[string]any{"status": model.OrderStatusManual, "update_time": now}).Error
	return nil
}

func (s *Service) finishSubmitFailure(proc *model.ProcurementOrder, conn *model.SiteConnection, message string, retryable bool) {
	now := model.Now()
	if retryable && conn != nil && model.IntValue(proc.RetryCount) < model.IntValue(conn.RetryMax) {
		intervals := ParseRetryIntervals(model.StringValue(conn.RetryIntervals))
		idx := model.IntValue(proc.RetryCount)
		if idx >= len(intervals) {
			idx = len(intervals) - 1
		}
		nextRetry := now.Add(intervals[idx])
		_, _ = s.transition(proc.Id, []string{ProcurementStatusSubmitting}, ProcurementStatusFailed, map[string]any{
			"retry_count":   model.IntValue(proc.RetryCount) + 1,
			"next_retry_at": nextRetry,
			"error_message": message,
			"update_time":   now,
		})
		return
	}
	rejected, _ := s.transition(proc.Id, []string{ProcurementStatusSubmitting}, ProcurementStatusRejected, map[string]any{
		"error_message": message,
		"update_time":   now,
	})
	if rejected {
		_ = s.DB.Table("sys_orders").Where("order_id = ? AND status = ?",
			proc.LocalOrderId, model.OrderStatusManual).
			Updates(map[string]any{"status": model.OrderStatusPaid, "update_time": now}).Error
	}
}

// PollProcurement queries an accepted upstream order.
func (s *Service) PollProcurement(ctx context.Context, id int) error {
	if err := s.available(); err != nil {
		return err
	}
	var proc model.ProcurementOrder
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&proc).Error; err != nil {
		return nil
	}
	if proc.Status != ProcurementStatusAccepted {
		return nil
	}
	conn, err := s.GetConnection(proc.ConnectionId)
	if err != nil || conn == nil {
		return nil
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		return err
	}
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	detail, err := client.GetOrder(reqCtx, model.Int64Value(proc.UpstreamOrderId))
	if err != nil {
		s.schedulePoll(&proc, 5*time.Minute)
		return nil
	}
	mapped := MapUpstreamStatus(detail.Status)
	switch mapped {
	case "delivered":
		var fulfillment *UpstreamFulfillment
		if detail.Fulfillment != nil {
			fulfillment = detail.Fulfillment
		}
		return s.ApplyUpstreamFulfillment(proc.Id, mapped, fulfillment)
	case "canceled":
		return s.ApplyUpstreamFulfillment(proc.Id, mapped, nil)
	case "refunded", "partially_refunded":
		return s.ApplyUpstreamFulfillment(proc.Id, mapped, detail.Fulfillment)
	default:
		s.schedulePoll(&proc, nextPollDelay(model.IntValue(proc.RetryCount)))
		return nil
	}
}

func nextPollDelay(retry int) time.Duration {
	switch {
	case retry < 3:
		return 60 * time.Second
	case retry < 6:
		return 3 * time.Minute
	case retry < 10:
		return 10 * time.Minute
	default:
		return 30 * time.Minute
	}
}

func (s *Service) schedulePoll(proc *model.ProcurementOrder, delay time.Duration) {
	now := model.Now()
	_ = s.DB.Table("sys_procurement_order").Where("id = ? AND status = ?", proc.Id, ProcurementStatusAccepted).
		Updates(map[string]any{
			"retry_count":   model.IntValue(proc.RetryCount) + 1,
			"next_retry_at": now.Add(delay),
			"update_time":   now,
		}).Error
}

// ApplyUpstreamFulfillment processes delivered/canceled/refunded upstream
// states from a callback or poll.
func (s *Service) ApplyUpstreamFulfillment(id int, status string, fulfillment *UpstreamFulfillment) error {
	var proc model.ProcurementOrder
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&proc).Error; err != nil {
		return nil
	}
	status = MapUpstreamStatus(status)
	now := model.Now()
	switch status {
	case "delivered":
		payload := ""
		if fulfillment != nil {
			payload = fulfillment.Payload
			if payload == "" && len(fulfillment.DeliveryData) > 0 {
				if encoded, err := json.Marshal(fulfillment.DeliveryData); err == nil {
					payload = string(encoded)
				}
			}
		}
		err := s.DB.Transaction(func(tx *gorm.DB) error {
			var order model.Orders
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("order_id = ?", proc.LocalOrderId).Take(&order).Error; err != nil {
				return nil
			}
			orderStatus := model.IntValue(order.Status)
			if orderStatus == model.OrderStatusRefunded || orderStatus == model.OrderStatusPartlyRefund {
				return tx.Table("sys_procurement_order").Where("id = ?", id).
					Updates(map[string]any{
						"status":           ProcurementStatusFulfilled,
						"upstream_payload": payload,
						"error_message":    "上游已交付，但本地订单已退款，需人工处理",
						"update_time":      now,
					}).Error
			}
			if orderStatus != model.OrderStatusDelivered {
				updates := map[string]any{
					"status":           model.OrderStatusDelivered,
					"card_secret_info": payload,
					"update_time":      now,
				}
				if err := tx.Table("sys_orders").Where("order_id = ?", proc.LocalOrderId).
					Updates(updates).Error; err != nil {
					return err
				}
			}
			return tx.Table("sys_procurement_order").Where("id = ?", id).
				Updates(map[string]any{
					"status":           ProcurementStatusFulfilled,
					"upstream_payload": payload,
					"error_message":    "",
					"update_time":      now,
				}).Error
		})
		if err == nil {
			s.WakeDownstreamCallback(proc.LocalOrderId)
		}
		return err
	case "canceled":
		return s.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Table("sys_procurement_order").Where("id = ?", id).
				Updates(map[string]any{
					"status": ProcurementStatusCanceled, "error_message": "上游取消订单", "update_time": now,
				}).Error; err != nil {
				return err
			}
			return tx.Table("sys_orders").Where("order_id = ? AND status = ?",
				proc.LocalOrderId, model.OrderStatusManual).
				Updates(map[string]any{"status": model.OrderStatusPaid, "update_time": now}).Error
		})
	case "refunded", "partially_refunded":
		target := ProcurementStatusRefunded
		if status == "partially_refunded" {
			target = ProcurementStatusPartiallyRefunded
		}
		return s.DB.Table("sys_procurement_order").Where("id = ?", id).
			Updates(map[string]any{"status": target, "update_time": now}).Error
	default:
		return nil
	}
}

// RetryProcurement resets a failed/rejected order for another submission.
func (s *Service) RetryProcurement(id int) error {
	now := model.Now()
	result := s.DB.Table("sys_procurement_order").
		Where("id = ? AND status IN ? AND deleted = 0", id, []string{ProcurementStatusFailed, ProcurementStatusRejected}).
		Updates(map[string]any{
			"status": ProcurementStatusPending, "retry_count": 0,
			"next_retry_at": now, "error_message": "", "update_time": now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("当前采购单状态不能重试")
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		_ = s.SubmitProcurement(ctx, id)
	}()
	return nil
}

// CancelProcurement cancels a procurement order locally or upstream.
func (s *Service) CancelProcurement(ctx context.Context, id int) error {
	var proc model.ProcurementOrder
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&proc).Error; err != nil {
		return errors.New("采购单不存在")
	}
	now := model.Now()
	switch proc.Status {
	case ProcurementStatusPending, ProcurementStatusFailed, ProcurementStatusRejected:
		return s.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Table("sys_procurement_order").Where("id = ?", id).
				Updates(map[string]any{"status": ProcurementStatusCanceled, "error_message": "人工取消", "update_time": now}).Error; err != nil {
				return err
			}
			return tx.Table("sys_orders").Where("order_id = ? AND status = ?",
				proc.LocalOrderId, model.OrderStatusManual).
				Updates(map[string]any{"status": model.OrderStatusPaid, "update_time": now}).Error
		})
	case ProcurementStatusAccepted:
		conn, err := s.GetConnection(proc.ConnectionId)
		if err != nil || conn == nil {
			return errors.New("连接不存在")
		}
		client, err := s.OpenClient(conn)
		if err != nil {
			return err
		}
		reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if err := client.CancelOrder(reqCtx, model.Int64Value(proc.UpstreamOrderId)); err != nil {
			return fmt.Errorf("上游取消失败: %w", err)
		}
		return s.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Table("sys_procurement_order").Where("id = ?", id).
				Updates(map[string]any{"status": ProcurementStatusCanceled, "error_message": "人工取消", "update_time": now}).Error; err != nil {
				return err
			}
			return tx.Table("sys_orders").Where("order_id = ? AND status = ?",
				proc.LocalOrderId, model.OrderStatusManual).
				Updates(map[string]any{"status": model.OrderStatusPaid, "update_time": now}).Error
		})
	default:
		return errors.New("当前采购单状态不能取消")
	}
}

// RefundProcurementTx marks procurement as canceled/refund-pending when a local
// order is refunded. Upstream calls are handled asynchronously.
func (s *Service) RefundProcurementTx(tx *gorm.DB, order *model.Orders, fullRefund bool) error {
	if tx == nil || order == nil {
		return nil
	}
	var proc model.ProcurementOrder
	err := tx.Where("local_order_id = ? AND deleted = 0", order.OrderId).Take(&proc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	now := model.Now()
	status := proc.Status
	switch status {
	case ProcurementStatusPending, ProcurementStatusFailed, ProcurementStatusRejected, ProcurementStatusSubmitting:
		return tx.Table("sys_procurement_order").Where("id = ?", proc.Id).
			Updates(map[string]any{
				"status": ProcurementStatusCanceled, "error_message": "本地订单已退款", "update_time": now,
			}).Error
	case ProcurementStatusAccepted, ProcurementStatusFulfilled:
		note := "本地订单已退款，需上游处理"
		if status == ProcurementStatusFulfilled {
			note = "本地订单已退款，上游已交付，需人工向上游申请退款"
		}
		return tx.Table("sys_procurement_order").Where("id = ?", proc.Id).
			Updates(map[string]any{
				"status": ProcurementStatusRefundPending, "error_message": note, "update_time": now,
			}).Error
	default:
		return nil
	}
}

// DueSubmissionIDs returns pending/failed procurement orders ready to submit.
// Stale `submitting` rows (crashed worker) are reset to failed first.
func (s *Service) DueSubmissionIDs(limit int) []int {
	now := model.Now()
	_ = s.DB.Table("sys_procurement_order").
		Where("deleted = 0 AND status = ? AND update_time <= ?", ProcurementStatusSubmitting, now.Add(-15*time.Minute)).
		Updates(map[string]any{"status": ProcurementStatusFailed, "next_retry_at": now, "update_time": now}).Error
	ids := make([]int, 0)
	_ = s.DB.Table("sys_procurement_order").
		Where("deleted = 0 AND status IN ? AND (next_retry_at IS NULL OR next_retry_at <= ?)",
			[]string{ProcurementStatusPending, ProcurementStatusFailed}, now).
		Order("id ASC").Limit(limit).Pluck("id", &ids).Error
	return ids
}

// DuePollIDs returns accepted procurement orders due for a status poll.
func (s *Service) DuePollIDs(limit int) []int {
	ids := make([]int, 0)
	now := model.Now()
	_ = s.DB.Table("sys_procurement_order").
		Where("deleted = 0 AND status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)",
			ProcurementStatusAccepted, now).
		Order("id ASC").Limit(limit).Pluck("id", &ids).Error
	return ids
}

// RefundPendingIDs returns orders needing upstream cancellation/refund follow-up.
func (s *Service) RefundPendingIDs(limit int) []int {
	ids := make([]int, 0)
	_ = s.DB.Table("sys_procurement_order").
		Where("deleted = 0 AND status = ?", ProcurementStatusRefundPending).
		Order("id ASC").Limit(limit).Pluck("id", &ids).Error
	return ids
}

// FollowUpRefundPending attempts to cancel an upstream accepted order and polls
// fulfilled orders for refund completion.
func (s *Service) FollowUpRefundPending(ctx context.Context, id int) error {
	var proc model.ProcurementOrder
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&proc).Error; err != nil {
		return nil
	}
	if proc.Status != ProcurementStatusRefundPending {
		return nil
	}
	conn, err := s.GetConnection(proc.ConnectionId)
	if err != nil || conn == nil {
		return nil
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		return nil
	}
	now := model.Now()
	if proc.UpstreamOrderId == nil || *proc.UpstreamOrderId <= 0 {
		return nil
	}
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	detail, getErr := client.GetOrder(reqCtx, *proc.UpstreamOrderId)
	if getErr != nil {
		return nil
	}
	switch MapUpstreamStatus(detail.Status) {
	case "canceled":
		return s.DB.Table("sys_procurement_order").Where("id = ?", id).
			Updates(map[string]any{"status": ProcurementStatusCanceled, "update_time": now}).Error
	case "refunded":
		return s.DB.Table("sys_procurement_order").Where("id = ?", id).
			Updates(map[string]any{"status": ProcurementStatusRefunded, "update_time": now}).Error
	case "partially_refunded":
		return s.DB.Table("sys_procurement_order").Where("id = ?", id).
			Updates(map[string]any{"status": ProcurementStatusPartiallyRefunded, "update_time": now}).Error
	case "delivered", "completed", "fulfilled":
		// Upstream delivered before the local refund; requires manual finance action.
		return nil
	default:
		// Try to cancel an order that has not been delivered yet.
		cancelCtx, cancelFn := context.WithTimeout(ctx, 15*time.Second)
		defer cancelFn()
		if err := client.CancelOrder(cancelCtx, *proc.UpstreamOrderId); err == nil {
			return s.DB.Table("sys_procurement_order").Where("id = ?", id).
				Updates(map[string]any{"status": ProcurementStatusCanceled, "update_time": now}).Error
		}
		return nil
	}
}

func (s *Service) transition(id int, from []string, to string, updates map[string]any) (bool, error) {
	if updates == nil {
		updates = map[string]any{}
	}
	updates["status"] = to
	updates["update_time"] = model.Now()
	result := s.DB.Table("sys_procurement_order").
		Where("id = ? AND status IN ? AND deleted = 0", id, from).
		Updates(updates)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func parseManualForm(raw *string) map[string]any {
	if raw == nil {
		return nil
	}
	text := strings.TrimSpace(*raw)
	if text == "" {
		return nil
	}
	var value map[string]any
	if err := json.Unmarshal([]byte(text), &value); err == nil {
		return value
	}
	// Storefront orders historically store attach_info in the Java map format
	// "{username=alice, region=cn}" rather than JSON. Parse that format so
	// manual-form data is still forwarded to the upstream.
	if strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") {
		inner := strings.TrimSpace(text[1 : len(text)-1])
		if inner == "" {
			return nil
		}
		result := map[string]any{}
		for _, part := range strings.Split(inner, ", ") {
			keyValue := strings.SplitN(part, "=", 2)
			if len(keyValue) != 2 {
				continue
			}
			key := strings.TrimSpace(keyValue[0])
			if key == "" {
				continue
			}
			result[key] = strings.TrimSpace(keyValue[1])
		}
		if len(result) > 0 {
			return result
		}
	}
	return nil
}
