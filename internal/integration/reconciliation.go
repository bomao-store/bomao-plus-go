package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"bomaos-admin-api-go/internal/model"
)

type ReconciliationRunInput struct {
	ConnectionID int
	Type         string
	Start        time.Time
	End          time.Time
	TenantID     int
}

func (s *Service) CreateReconciliationJob(input ReconciliationRunInput) (*model.ReconciliationJob, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	input.Type = strings.ToLower(strings.TrimSpace(input.Type))
	switch input.Type {
	case ReconciliationTypeStatus, ReconciliationTypeAmount, ReconciliationTypeFull:
	default:
		return nil, errors.New("对账类型不正确")
	}
	if input.ConnectionID <= 0 || input.End.Before(input.Start) {
		return nil, errors.New("对账参数不正确")
	}
	conn, err := s.GetConnection(input.ConnectionID)
	if err != nil || conn == nil || model.IntValue(conn.TenantId) != input.TenantID {
		return nil, errors.New("连接不存在")
	}
	now := model.Now()
	start := model.NewTimestamp(input.Start)
	end := model.NewTimestamp(input.End)
	job := &model.ReconciliationJob{
		ConnectionId:    input.ConnectionID,
		Type:            input.Type,
		Status:          ReconciliationStatusPending,
		TimeRangeStart:  start,
		TimeRangeEnd:    end,
		TotalCount:      webPtr(0),
		MatchedCount:    webPtr(0),
		MismatchedCount: webPtr(0),
		TenantId:        webPtr(input.TenantID),
		CreateTime:      now,
		UpdateTime:      now,
		Deleted:         webPtr(0),
	}
	if err := s.DB.Table("sys_reconciliation_job").Create(job).Error; err != nil {
		return nil, err
	}
	return job, nil
}

// RunReconciliationJob executes a reconciliation job. It is intended to run in
// a goroutine so the admin request returns immediately.
func (s *Service) RunReconciliationJob(id int) {
	var job model.ReconciliationJob
	if err := s.DB.Where("id = ? AND deleted = 0", id).Take(&job).Error; err != nil {
		return
	}
	now := model.Now()
	_ = s.DB.Table("sys_reconciliation_job").Where("id = ?", id).
		Updates(map[string]any{"status": ReconciliationStatusRunning, "started_at": now, "update_time": now}).Error
	fail := func(message string) {
		_ = s.DB.Table("sys_reconciliation_job").Where("id = ?", id).
			Updates(map[string]any{
				"status": ReconciliationStatusFailed, "result_json": fmt.Sprintf(`{"error":%q}`, message),
				"finished_at": model.Now(), "update_time": model.Now(),
			}).Error
	}
	conn, err := s.GetConnection(job.ConnectionId)
	if err != nil || conn == nil {
		fail("连接不存在")
		return
	}
	client, err := s.OpenClient(conn)
	if err != nil {
		fail("连接密钥解密失败")
		return
	}
	start := model.Timestamp{}
	if job.TimeRangeStart != nil {
		start = *job.TimeRangeStart
	}
	end := model.Timestamp{}
	if job.TimeRangeEnd != nil {
		end = *job.TimeRangeEnd
	}
	procurements := make([]model.ProcurementOrder, 0)
	if err := s.DB.Where("connection_id = ? AND deleted = 0 AND create_time BETWEEN ? AND ?",
		job.ConnectionId, start, end).Find(&procurements).Error; err != nil {
		fail("读取采购单失败")
		return
	}
	checkStatus := job.Type == ReconciliationTypeStatus || job.Type == ReconciliationTypeFull
	checkAmount := job.Type == ReconciliationTypeAmount || job.Type == ReconciliationTypeFull
	items := make([]model.ReconciliationItem, 0)
	skipped, errorCount := 0, 0
	for i := range procurements {
		proc := &procurements[i]
		if proc.UpstreamOrderId == nil || *proc.UpstreamOrderId <= 0 {
			skipped++
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		detail, getErr := client.GetOrder(ctx, *proc.UpstreamOrderId)
		cancel()
		if getErr != nil {
			errorCount++
			continue
		}
		upstreamStatus := MapUpstreamStatus(detail.Status)
		statusMismatch := checkStatus && !ProcureStatusConsistent(proc.Status, upstreamStatus)
		amountMismatch := false
		upstreamAmount := decimal.Zero
		if checkAmount {
			upstreamAmount = ParsePrice(detail.Amount).Round(2)
			localAmount := model.DecimalValue(proc.UpstreamAmount)
			if upstreamAmount.IsPositive() && localAmount.IsPositive() {
				amountMismatch = !localAmount.Equal(upstreamAmount)
			}
		}
		mismatchType := ""
		switch {
		case statusMismatch && amountMismatch:
			mismatchType = "both"
		case statusMismatch:
			mismatchType = "status"
		case amountMismatch:
			mismatchType = "amount"
		}
		if mismatchType == "" {
			continue
		}
		items = append(items, model.ReconciliationItem{
			JobId:              id,
			ProcurementOrderId: proc.Id,
			LocalOrderNo:       proc.LocalOrderNo,
			UpstreamOrderNo:    model.StringValue(proc.UpstreamOrderNo),
			LocalStatus:        proc.Status,
			UpstreamStatus:     upstreamStatus,
			LocalAmount:        proc.UpstreamAmount,
			UpstreamAmount:     webPtr(upstreamAmount),
			MismatchType:       webPtr(mismatchType),
			Resolved:           webPtr(0),
			TenantId:           job.TenantId,
			CreateTime:         model.Now(),
			Deleted:            webPtr(0),
		})
	}
	if len(items) > 0 {
		if err := s.DB.Table("sys_reconciliation_item").Create(&items).Error; err != nil {
			fail("写入对账差异失败")
			return
		}
	}
	total := len(procurements) - skipped - errorCount
	matched := total - len(items)
	result, _ := json.Marshal(map[string]any{
		"total": total, "matched": matched, "mismatched": len(items),
		"skipped": skipped, "errors": errorCount,
	})
	_ = s.DB.Table("sys_reconciliation_job").Where("id = ?", id).
		Updates(map[string]any{
			"status":           ReconciliationStatusCompleted,
			"total_count":      total,
			"matched_count":    matched,
			"mismatched_count": len(items),
			"result_json":      string(result),
			"finished_at":      model.Now(),
			"update_time":      model.Now(),
		}).Error
}

func (s *Service) ResolveReconciliationItem(itemID, adminID int, remark string) error {
	if err := s.available(); err != nil {
		return err
	}
	now := model.Now()
	result := s.DB.Table("sys_reconciliation_item").
		Where("id = ? AND resolved = 0 AND deleted = 0", itemID).
		Updates(map[string]any{
			"resolved": 1, "resolved_by": adminID, "resolved_at": now,
			"remark": strings.TrimSpace(remark),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("差异项不存在或已处理")
	}
	return nil
}

// JobItems loads the items belonging to one job.
func (s *Service) JobItems(jobID int) ([]model.ReconciliationItem, error) {
	items := make([]model.ReconciliationItem, 0)
	err := s.DB.Where("job_id = ? AND deleted = 0", jobID).Order("id ASC").Find(&items).Error
	return items, err
}
