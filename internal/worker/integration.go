package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/integration"
)

// IntegrationWorker drives procurement submission/polling, refund follow-up
// and downstream callbacks. Status transitions are claimed in the database, so
// duplicate work across instances is mostly harmless.
type IntegrationWorker struct {
	db      *gorm.DB
	redis   *cache.Client
	service *integration.Service
	running atomic.Bool
}

func NewIntegration(db *gorm.DB, redis *cache.Client, service *integration.Service) *IntegrationWorker {
	return &IntegrationWorker{db: db, redis: redis, service: service}
}

func (w *IntegrationWorker) Start(ctx context.Context) {
	if w == nil || w.service == nil || !w.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer w.running.Store(false)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		w.tick(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.tick(ctx)
			}
		}
	}()
}

func (w *IntegrationWorker) tick(ctx context.Context) {
	for _, id := range w.service.DueSubmissionIDs(5) {
		id := id
		go func() {
			callCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			if err := w.service.SubmitProcurement(callCtx, id); err != nil {
				slog.Warn("integration: submit procurement failed", "id", id, "error", err)
			}
		}()
	}
	for _, id := range w.service.DuePollIDs(5) {
		id := id
		go func() {
			callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			if err := w.service.PollProcurement(callCtx, id); err != nil {
				slog.Warn("integration: poll procurement failed", "id", id, "error", err)
			}
		}()
	}
	for _, id := range w.service.RefundPendingIDs(3) {
		id := id
		go func() {
			callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			if err := w.service.FollowUpRefundPending(callCtx, id); err != nil {
				slog.Warn("integration: follow up refund failed", "id", id, "error", err)
			}
		}()
	}
	for _, id := range w.service.DueCallbackIDs(5) {
		id := id
		lockKey := ""
		if w.redis != nil {
			lockKey = fmt.Sprintf("bomaos:integration:callback:%d", id)
			ok, err := w.redis.SetIfAbsent(ctx, lockKey, "1", 2*time.Minute)
			if err == nil && !ok {
				// Another instance holds the lock; skip this round.
				continue
			}
			// On Redis errors, proceed without the lock: duplicate callbacks
			// are preferable to silently never delivering them. Downstream
			// sites should already be idempotent by downstream_order_no.
			if err != nil {
				lockKey = ""
			}
		}
		go func(key string) {
			if key != "" {
				defer w.redis.Delete(context.Background(), key)
			}
			callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
			defer cancel()
			if err := w.service.SendDownstreamCallback(callCtx, id); err != nil {
				slog.Warn("integration: downstream callback failed", "id", id, "error", err)
			}
		}(lockKey)
	}
}
