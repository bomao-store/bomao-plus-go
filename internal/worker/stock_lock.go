// Package worker contains background jobs migrated from the Java @Scheduled
// components.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/model"
)

const (
	// stockLockReleaseLockKey is the Redis lock shared by all instances.
	stockLockReleaseLockKey = "bomaos:worker:stock-lock-release:lock"
	// stockLockReleaseLockTTL bounds one release sweep.
	stockLockReleaseLockTTL = time.Minute
	// stockLockReleaseInterval is how often expired order locks are released.
	stockLockReleaseInterval = 30 * time.Second
	// stockLockReleaseBatch limits how many orders one sweep processes.
	stockLockReleaseBatch = 200
)

// StockLockRelease releases the inventory reserved by unpaid orders whose
// configured lock window has elapsed. The reservation counter lives on
// sys_product_sku.locked_stock and is decremented exactly once per order.
type StockLockRelease struct {
	db    *gorm.DB
	redis *cache.Client
	// running prevents Start from launching duplicate scheduling loops.
	running atomic.Bool
}

// NewStockLockRelease builds the worker from its infrastructure dependencies.
func NewStockLockRelease(db *gorm.DB, redis *cache.Client) *StockLockRelease {
	return &StockLockRelease{db: db, redis: redis}
}

// ReleaseExpired releases at most limit expired reservations and returns the
// number of orders unlocked.
func (s *StockLockRelease) ReleaseExpired(ctx context.Context, now time.Time, limit int) (int, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("worker: stock lock release requires a database")
	}
	if limit <= 0 {
		limit = stockLockReleaseBatch
	}
	var orderIDs []string
	if err := s.db.WithContext(ctx).Table("sys_orders").
		Where("status = ? AND stock_locked = 1 AND stock_lock_expire_time IS NOT NULL AND stock_lock_expire_time <= ?",
			model.OrderStatusUnpaid, now.In(model.Location())).
		Order("stock_lock_expire_time ASC").
		Limit(limit).
		Pluck("order_id", &orderIDs).Error; err != nil {
		return 0, err
	}
	released := 0
	for _, orderID := range orderIDs {
		ok, err := s.releaseOne(ctx, orderID, now)
		if err != nil {
			slog.Error("stock lock release: order failed", "order_id", orderID, "error", err)
			continue
		}
		if ok {
			released++
		}
	}
	return released, nil
}

func (s *StockLockRelease) releaseOne(ctx context.Context, orderID string, now time.Time) (bool, error) {
	released := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").Where("order_id = ?", orderID).Take(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		if model.IntValue(order.Status) != model.OrderStatusUnpaid ||
			model.IntValue(order.StockLocked) != 1 || order.StockLockExpire == nil ||
			order.StockLockExpire.After(now.In(model.Location())) {
			return nil
		}
		number := model.IntValue(order.Number)
		if order.SkuId != nil && number > 0 {
			if err := tx.Table("sys_product_sku").Where("sku_id = ?", *order.SkuId).
				UpdateColumn("locked_stock", gorm.Expr("GREATEST(locked_stock - ?, 0)", number)).Error; err != nil {
				return err
			}
		}
		result := tx.Table("sys_orders").
			Where("order_id = ? AND stock_locked = 1", orderID).
			Updates(map[string]any{
				"stock_locked": 0,
				"update_time":  time.Now().In(model.Location()),
			})
		if result.Error != nil {
			return result.Error
		}
		released = result.RowsAffected > 0
		return nil
	})
	return released, err
}

// Start launches the periodic release loop. Calling Start more than once while
// a loop is running is a no-op.
func (s *StockLockRelease) Start(ctx context.Context) {
	if s == nil || s.db == nil || !s.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer s.running.Store(false)
		ticker := time.NewTicker(stockLockReleaseInterval)
		defer ticker.Stop()
		s.runOnce(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.runOnce(ctx)
			}
		}
	}()
}

func (s *StockLockRelease) runOnce(ctx context.Context) {
	release := func() {}
	if s.redis != nil {
		acquired, err := s.redis.SetIfAbsent(ctx, stockLockReleaseLockKey, "1", stockLockReleaseLockTTL)
		switch {
		case err != nil:
			// Releasing expired stock is safety-critical; do not leave the
			// reservation stuck just because Redis is temporarily down.
			slog.Warn("stock lock release: redis unavailable, running without distributed lock", "error", err)
		case !acquired:
			slog.Debug("stock lock release: another instance holds the lock")
			return
		default:
			release = func() { s.redis.Delete(context.Background(), stockLockReleaseLockKey) }
		}
	} else {
		slog.Debug("stock lock release: redis is nil, running without a distributed lock")
	}
	defer release()

	count, err := s.ReleaseExpired(ctx, time.Now(), stockLockReleaseBatch)
	if err != nil {
		slog.Error("stock lock release: sweep failed", "error", err)
		return
	}
	if count > 0 {
		slog.Info("stock lock release: expired order locks released", "count", count)
	}
}
