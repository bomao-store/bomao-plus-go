package handler

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/web"
)

// maxStockLockMinutes caps the configurable lock window at 24 hours.
const maxStockLockMinutes = 1440

// stockLockMinutes returns the configured unpaid-order stock lock window.
// 0 disables stock locking; a missing setting also keeps the legacy behaviour
// so a broken settings row can never block checkout.
func (h *Handler) stockLockMinutes() int {
	setting, err := h.storeSetting()
	if err != nil || setting == nil || setting.StockLockMinutes == nil {
		return 0
	}
	minutes := *setting.StockLockMinutes
	if minutes <= 0 {
		return 0
	}
	if minutes > maxStockLockMinutes {
		return maxStockLockMinutes
	}
	return minutes
}

// cardStockAvailability returns the sellable quantity and the largest single
// row capacity for a SKU backed by card secrets. Shared cards (card_type=1)
// are consumed from one row, so both values matter.
func cardStockAvailability(db *gorm.DB, sku *model.ProductSku, tenant int) (int, int, error) {
	q := db.Table("sys_card_secret").
		Where("sku_id = ? AND status = 0 AND is_deleted = 0 AND tenant_id = ?", sku.SkuId, tenant)
	if model.IntValue(sku.CardType) == 0 {
		var count int64
		if err := q.Count(&count).Error; err != nil {
			return 0, 0, err
		}
		return int(count), int(count), nil
	}
	var stats struct {
		Total    int64 `gorm:"column:total_count"`
		MaxCount int64 `gorm:"column:max_count"`
	}
	if err := q.Select("COALESCE(SUM(total_count),0) AS total_count, COALESCE(MAX(total_count),0) AS max_count").
		Scan(&stats).Error; err != nil {
		return 0, 0, err
	}
	return int(stats.Total), int(stats.MaxCount), nil
}

// lockOrderStockTx reserves the order quantity for this SKU. It must run in
// the same transaction that inserts the order. The caller owns the returned
// lock deadline so every reservation uses the configured window captured at
// checkout time.
func (h *Handler) lockOrderStockTx(tx *gorm.DB, product *model.Product, sku *model.ProductSku,
	number, tenant, minutes int) (bool, error) {
	if tx == nil || product == nil || sku == nil || number <= 0 || minutes <= 0 {
		return false, nil
	}
	// Serialise every reservation change for this SKU. Payments and the
	// release worker take the same row lock before touching locked_stock.
	var lockedSku model.ProductSku
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Table("sys_product_sku").Where("sku_id = ?", sku.SkuId).Take(&lockedSku).Error; err != nil {
		return false, err
	}
	lockedStock := model.IntValue(lockedSku.LockedStock)
	if model.IntValue(product.StockSource) == 1 {
		available, maxRow, err := cardStockAvailability(tx, sku, tenant)
		if err != nil {
			return false, err
		}
		if available-lockedStock < number || (model.IntValue(sku.CardType) == 1 && maxRow < number) {
			return false, web.NewBusiness("该商品库存不足")
		}
	} else if model.IntValue(lockedSku.ManualStock)-lockedStock < number {
		return false, web.NewBusiness("该商品库存不足")
	}
	if err := tx.Table("sys_product_sku").Where("sku_id = ?", sku.SkuId).
		UpdateColumn("locked_stock", gorm.Expr("locked_stock + ?", number)).Error; err != nil {
		return false, err
	}
	return true, nil
}

// consumeOrderStockLockTx converts this order's reservation into a real sale.
// It runs before card secrets or manual stock are consumed, keeps other
// unpaid orders' reservations intact, and must execute inside the payment
// transaction so a rollback restores the reservation.
func (h *Handler) consumeOrderStockLockTx(tx *gorm.DB, order *model.Orders) error {
	if order == nil || model.IntValue(order.StockLocked) != 1 {
		return nil
	}
	number := model.IntValue(order.Number)
	if order.SkuId != nil && number > 0 {
		if err := tx.Table("sys_product_sku").Where("sku_id = ?", *order.SkuId).
			UpdateColumn("locked_stock", gorm.Expr("GREATEST(locked_stock - ?, 0)", number)).Error; err != nil {
			return err
		}
	}
	order.StockLocked = web.Ptr(0)
	return nil
}

// remainingLockedStockTx returns the reservations still held by other unpaid
// orders for the SKU. The SKU row lock also serialises this payment against
// new orders reserving the same stock.
func (h *Handler) remainingLockedStockTx(tx *gorm.DB, skuID int) (int, error) {
	var sku model.ProductSku
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Table("sys_product_sku").Where("sku_id = ?", skuID).Take(&sku).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil
		}
		return 0, err
	}
	return model.IntValue(sku.LockedStock), nil
}

// releaseOrderStockTx returns an unpaid order's reservation to the sellable
// pool. It is idempotent because both the order flag and the counter are
// updated in the caller's transaction.
func (h *Handler) releaseOrderStockTx(tx *gorm.DB, order *model.Orders) error {
	if order == nil || model.IntValue(order.StockLocked) != 1 {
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
		Where("order_id = ? AND stock_locked = 1", order.OrderId).
		Updates(map[string]any{
			"stock_locked": 0,
			"update_time":  time.Now().In(model.Location()),
		})
	if result.Error != nil {
		return result.Error
	}
	order.StockLocked = web.Ptr(0)
	return nil
}

// deleteUnpaidOrderAndReleaseStock removes an unpaid order together with its
// reseller snapshot and reservation. Used by compensation paths where the
// payment transaction rolled back after the order had already been created.
func (h *Handler) deleteUnpaidOrderAndReleaseStock(orderID string) {
	if h == nil || h.Svc == nil || h.Svc.Store == nil || orderID == "" {
		return
	}
	_ = h.Svc.Store.DB.Transaction(func(tx *gorm.DB) error {
		var order model.Orders
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("sys_orders").Where("order_id = ?", orderID).Take(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		if model.IntValue(order.Status) != model.OrderStatusUnpaid {
			return nil
		}
		if err := h.releaseOrderStockTx(tx, &order); err != nil {
			return err
		}
		if err := tx.Table("sys_reseller_order_snapshot").Where("order_id = ?", orderID).Delete(nil).Error; err != nil {
			return err
		}
		return tx.Table("sys_orders").Where("order_id = ? AND status = ?", orderID, model.OrderStatusUnpaid).
			Delete(nil).Error
	})
}
