package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/model"
)

const (
	resellerSettlementLockKey = "bomaos:worker:reseller-settlement:lock"
	resellerSettlementLockTTL = 5 * time.Minute
	resellerLedgerPending     = "pending_confirm"
	resellerLedgerAvailable   = "available"
	resellerLedgerLocked      = "locked"
	resellerBalanceNormal     = "normal"
	resellerBalanceNegative   = "negative_balance"
	resellerBalanceFrozen     = "frozen_review"
	resellerBalanceDisabled   = "disabled"
)

// ResellerSettlement promotes matured pending-confirm profit entries to
// available. With the default settlement_confirm_days=0 profits are credited
// immediately, so this worker is a no-op until the delay is configured.
type ResellerSettlement struct {
	db      *gorm.DB
	redis   *cache.Client
	running atomic.Bool
}

func NewResellerSettlement(db *gorm.DB, redis *cache.Client) *ResellerSettlement {
	return &ResellerSettlement{db: db, redis: redis}
}

// ConfirmDue marks pending entries whose available_at has passed as available
// and refreshes each affected balance account.
func (w *ResellerSettlement) ConfirmDue(ctx context.Context, now time.Time) (int64, error) {
	if w == nil || w.db == nil {
		return 0, errors.New("worker: reseller settlement requires a database")
	}
	var resellerIDs []int
	if err := w.db.WithContext(ctx).Table("sys_reseller_ledger_entry").
		Select("DISTINCT reseller_id").
		Where("status = ? AND available_at IS NOT NULL AND available_at <= ? AND deleted = 0",
			resellerLedgerPending, now.In(model.Location())).
		Scan(&resellerIDs).Error; err != nil {
		return 0, err
	}
	if len(resellerIDs) == 0 {
		return 0, nil
	}
	var affected int64
	err := w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Table("sys_reseller_ledger_entry").
			Where("status = ? AND available_at IS NOT NULL AND available_at <= ? AND deleted = 0",
				resellerLedgerPending, now.In(model.Location())).
			Updates(map[string]any{"status": resellerLedgerAvailable, "update_time": now.In(model.Location())})
		if result.Error != nil {
			return result.Error
		}
		affected = result.RowsAffected
		for _, resellerID := range resellerIDs {
			if err := refreshSettlementBalance(tx, resellerID, now); err != nil {
				return err
			}
		}
		return nil
	})
	return affected, err
}

func refreshSettlementBalance(tx *gorm.DB, resellerID int, now time.Time) error {
	var sums struct {
		Available decimal.Decimal `gorm:"column:available"`
		Locked    decimal.Decimal `gorm:"column:locked"`
	}
	if err := tx.Table("sys_reseller_ledger_entry").
		Select(`COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END), 0) AS available,
			COALESCE(SUM(CASE WHEN status = ? THEN amount ELSE 0 END), 0) AS locked`,
			resellerLedgerAvailable, resellerLedgerLocked).
		Where("reseller_id = ? AND deleted = 0", resellerID).Scan(&sums).Error; err != nil {
		return err
	}
	available := sums.Available.Round(2)
	locked := sums.Locked.Round(2)
	negative := decimal.Zero
	status := resellerBalanceNormal
	if available.LessThan(decimal.Zero) {
		negative = available.Abs().Round(2)
		status = resellerBalanceNegative
	}
	var count int64
	if err := tx.Table("sys_reseller_balance_account").
		Where("reseller_id = ? AND deleted = 0", resellerID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		tenantID := 2
		var tenantRow struct {
			TenantId *int `gorm:"column:tenant_id"`
		}
		if err := tx.Table("sys_reseller_profile").Select("tenant_id").Where("id = ?", resellerID).
			Take(&tenantRow).Error; err == nil && tenantRow.TenantId != nil {
			tenantID = *tenantRow.TenantId
		}
		return tx.Table("sys_reseller_balance_account").Create(map[string]any{
			"reseller_id":      resellerID,
			"status":           status,
			"available_amount": available,
			"locked_amount":    locked,
			"negative_amount":  negative,
			"tenant_id":        tenantID,
			"deleted":          0,
			"create_time":      now,
			"update_time":      now,
		}).Error
	}
	return tx.Table("sys_reseller_balance_account").
		Where("reseller_id = ? AND deleted = 0", resellerID).
		Updates(map[string]any{
			"status": gorm.Expr(`CASE WHEN status IN (?, ?) THEN status WHEN ? < 0 THEN ? ELSE ? END`,
				resellerBalanceFrozen, resellerBalanceDisabled, available, resellerBalanceNegative, resellerBalanceNormal),
			"available_amount": available,
			"locked_amount":    locked,
			"negative_amount":  negative,
			"update_time":      now,
		}).Error
}

func (w *ResellerSettlement) Start(ctx context.Context) {
	if w == nil || !w.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer w.running.Store(false)
		// Promote entries whose confirm window elapsed while the process was
		// down before waiting for the first hourly tick.
		w.runOnce(ctx)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.runOnce(ctx)
			}
		}
	}()
}

func (w *ResellerSettlement) runOnce(ctx context.Context) {
	release := func() {}
	if w.redis != nil {
		var acquired bool
		release, acquired = w.redis.Lock(ctx, resellerSettlementLockKey, resellerSettlementLockTTL)
		if !acquired {
			return
		}
	}
	defer release()
	count, err := w.ConfirmDue(ctx, time.Now())
	if err != nil {
		slog.Error("reseller settlement: confirm failed", "error", err)
		return
	}
	if count > 0 {
		slog.Info("reseller settlement: profit entries confirmed", "count", count)
	}
}
