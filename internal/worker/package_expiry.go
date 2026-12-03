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

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/model"
	"bomaos-admin-api-go/internal/service"
)

const (
	// packageExpiryLockKey is the Redis lock shared by all instances.
	packageExpiryLockKey = "bomaos:worker:package-expiry:lock"
	// packageExpiryLockTTL bounds the lock; the job itself is one UPDATE.
	packageExpiryLockTTL = 10 * time.Minute
	// packageExpiryTenantID mirrors the tenant hard-coded by the Java query.
	packageExpiryTenantID = 2
)

// PackageExpiry expires agent memberships (sys_member.is_agent 1 -> 2). It is
// the Go counterpart of scheduling/PackageExpiryChecker. The Java version also
// has TODO-only hooks for expiry reminders; those are intentionally omitted.
type PackageExpiry struct {
	db    *gorm.DB
	redis *cache.Client
	// running prevents Start from launching duplicate scheduling loops.
	running atomic.Bool
}

// NewPackageExpiry builds the worker from its two infrastructure
// dependencies. It does not read configuration, so it is safe to construct
// anywhere (including tests).
func NewPackageExpiry(db *gorm.DB, redis *cache.Client) *PackageExpiry {
	return &PackageExpiry{db: db, redis: redis}
}

// NewPackageExpiryFromService is a convenience constructor for the application
// wiring: worker may import service, while service never imports worker, so no
// import cycle is introduced.
func NewPackageExpiryFromService(svc *service.Service) *PackageExpiry {
	if svc == nil {
		return &PackageExpiry{}
	}
	var db *gorm.DB
	if svc.Store != nil {
		db = svc.Store.DB
	}
	return &PackageExpiry{db: db, redis: svc.Redis}
}

// ExpiryCutoff normalises now to the application timezone (Asia/Shanghai).
// Every member whose agent_expire_date is at or before the returned instant is
// expired.
func ExpiryCutoff(now time.Time) time.Time {
	return now.In(model.Location())
}

// ShouldExpire is the pure decision used by the Java loop: only is_agent=1
// members whose expiry has already been reached expire.
func ShouldExpire(isAgent int, agentExpireDate *time.Time, now time.Time) bool {
	if isAgent != 1 || agentExpireDate == nil {
		return false
	}
	return !agentExpireDate.After(ExpiryCutoff(now))
}

// NextMidnight returns the next midnight in Asia/Shanghai strictly after now,
// matching the Java cron "0 0 0 * * *" (server timezone GMT+8).
func NextMidnight(now time.Time) time.Time {
	loc := model.Location()
	local := now.In(loc)
	return time.Date(local.Year(), local.Month(), local.Day()+1, 0, 0, 0, 0, loc)
}

// CheckAndExpire performs the bulk expiry update:
//
//	UPDATE sys_member SET is_agent=2
//	WHERE is_agent=1 AND agent_expire_date <= ? AND deleted=0 AND tenant_id=2
//
// It returns the number of affected rows.
func (p *PackageExpiry) CheckAndExpire(ctx context.Context, now time.Time) (int64, error) {
	if p == nil || p.db == nil {
		return 0, errors.New("worker: package expiry requires a database")
	}

	result := p.db.WithContext(ctx).
		Table("sys_member").
		Where("is_agent = ? AND agent_expire_date <= ? AND deleted = ? AND tenant_id = ?",
			1, ExpiryCutoff(now), 0, packageExpiryTenantID).
		Update("is_agent", 2)
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// Start launches the daily scheduler in the background. It runs once per day
// at 00:00 Asia/Shanghai and returns when ctx is cancelled. Calling Start more
// than once while a loop is running is a no-op.
func (p *PackageExpiry) Start(ctx context.Context) {
	if p == nil || !p.running.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer p.running.Store(false)
		p.loop(ctx)
	}()
}

func (p *PackageExpiry) loop(ctx context.Context) {
	for {
		next := NextMidnight(time.Now())
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			p.runOnce(ctx)
		}
	}
}

func (p *PackageExpiry) runOnce(ctx context.Context) {
	release := func() {}
	if p.redis != nil {
		var acquired bool
		release, acquired = p.redis.Lock(ctx, packageExpiryLockKey, packageExpiryLockTTL)
		if !acquired {
			slog.Debug("package expiry: another instance holds the lock")
			return
		}
	} else {
		slog.Warn("package expiry: redis is nil, running without a distributed lock")
	}
	defer release()

	count, err := p.CheckAndExpire(ctx, time.Now())
	if err != nil {
		slog.Error("package expiry: update failed", "error", err)
		return
	}
	slog.Info("package expiry: agent memberships expired", "count", count)
}
