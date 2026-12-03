// Package indexnow implements the batch IndexNow submission service. It is
// driven by the Go admin backend: the scheduler and the manual "run now"
// endpoint both call StartRun, which submits every active reseller domain by
// calling the storefront's per-domain /api/indexnow/submit endpoint.
package indexnow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/cache"
	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/model"
)

const (
	ScheduleDaily    = "daily"
	ScheduleInterval = "interval"

	TriggerManual   = "manual"
	TriggerSchedule = "schedule"

	StatusRunning = "running"
	StatusSuccess = "success"
	StatusPartial = "partial"
	StatusFailed  = "failed"

	indexNowLockKey   = "bomaos:worker:indexnow:lock"
	indexNowLockTTL   = 5 * time.Minute
	indexNowLockRenew = 100 * time.Second
	maxLogLength      = 500
)

var (
	ErrDisabled = errors.New("IndexNow 功能未开启")
	ErrRunning  = errors.New("已有 IndexNow 提交任务在执行")
)

// Domain is one active reseller domain selected for submission.
type Domain struct {
	Id          int     `gorm:"column:id" json:"id"`
	Domain      string  `gorm:"column:domain" json:"domain"`
	ResellerId  int     `gorm:"column:reseller_id" json:"resellerId"`
	MemberEmail *string `gorm:"column:member_email" json:"memberEmail,omitempty"`
}

// Service owns the IndexNow settings, scheduler and batch execution.
type Service struct {
	cfg    *config.Config
	db     *gorm.DB
	redis  *cache.Client
	client *http.Client

	mu      sync.Mutex
	running bool
}

func New(cfg *config.Config, db *gorm.DB, redis *cache.Client) *Service {
	timeout := 60 * time.Second
	if cfg != nil && cfg.IndexNow.RequestTimeoutSeconds > 0 {
		timeout = time.Duration(cfg.IndexNow.RequestTimeoutSeconds) * time.Second
	}
	return &Service{
		cfg:   cfg,
		db:    db,
		redis: redis,
		client: &http.Client{
			Timeout: timeout,
			// A redirect would turn our POST into a GET and could point at an
			// unexpected host; treat any 3xx as a failed submission.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// SettingsView is the admin settings response.
type SettingsView struct {
	Enabled              int                `json:"enabled"`
	ScheduleMode         string             `json:"scheduleMode"`
	DailyTime            string             `json:"dailyTime"`
	IntervalMinutes      int                `json:"intervalMinutes"`
	IncludeMainSite      int                `json:"includeMainSite"`
	MainHosts            []string           `json:"mainHosts"`
	LastRunAt            *model.Timestamp   `json:"lastRunAt"`
	UpdateTime           *model.Timestamp   `json:"updateTime"`
	ActiveDomains        int64              `json:"activeDomains"`
	Running              bool               `json:"running"`
	LatestRun            *model.IndexNowRun `json:"latestRun"`
	StorefrontConfigured bool               `json:"storefrontConfigured"`
	SecretConfigured     bool               `json:"secretConfigured"`
}

// SaveSettingsInput supports partial updates from the admin form.
type SaveSettingsInput struct {
	Enabled         *int    `json:"enabled"`
	ScheduleMode    *string `json:"scheduleMode"`
	DailyTime       *string `json:"dailyTime"`
	IntervalMinutes *int    `json:"intervalMinutes"`
	IncludeMainSite *int    `json:"includeMainSite"`
}

func (s *Service) configured() bool {
	return s != nil && s.cfg != nil &&
		strings.TrimSpace(s.cfg.IndexNow.StorefrontURL) != "" &&
		strings.TrimSpace(s.cfg.IndexNow.Secret) != ""
}

func (s *Service) setting(ctx context.Context) (*model.IndexNowSetting, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("indexnow: database is not configured")
	}
	var setting model.IndexNowSetting
	err := s.db.WithContext(ctx).Where("id = 1").Take(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		setting = model.IndexNowSetting{
			Id:              1,
			Enabled:         0,
			ScheduleMode:    ScheduleDaily,
			DailyTime:       "03:00",
			IntervalMinutes: 1440,
			IncludeMainSite: 1,
			UpdateTime:      model.Now(),
		}
		if createErr := s.db.WithContext(ctx).Create(&setting).Error; createErr != nil {
			return nil, createErr
		}
		return &setting, nil
	}
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// Settings returns the global configuration plus a small dashboard summary.
func (s *Service) Settings(ctx context.Context) (*SettingsView, error) {
	setting, err := s.setting(ctx)
	if err != nil {
		return nil, err
	}
	domains, err := s.ActiveDomains(ctx)
	if err != nil {
		return nil, err
	}
	mainHosts, err := s.MainHosts(ctx)
	if err != nil {
		return nil, err
	}
	latest, err := s.LatestRun(ctx)
	if err != nil {
		return nil, err
	}
	return &SettingsView{
		Enabled:              setting.Enabled,
		ScheduleMode:         setting.ScheduleMode,
		DailyTime:            setting.DailyTime,
		IntervalMinutes:      setting.IntervalMinutes,
		IncludeMainSite:      setting.IncludeMainSite,
		MainHosts:            mainHosts,
		LastRunAt:            setting.LastRunAt,
		UpdateTime:           setting.UpdateTime,
		ActiveDomains:        int64(len(domains)),
		Running:              s.isRunning(),
		LatestRun:            latest,
		StorefrontConfigured: s.cfg != nil && strings.TrimSpace(s.cfg.IndexNow.StorefrontURL) != "",
		SecretConfigured:     s.cfg != nil && strings.TrimSpace(s.cfg.IndexNow.Secret) != "",
	}, nil
}

// SaveSettings validates and persists the global configuration.
func (s *Service) SaveSettings(ctx context.Context, input SaveSettingsInput) (*model.IndexNowSetting, error) {
	setting, err := s.setting(ctx)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{"update_time": model.Now()}

	if input.Enabled != nil {
		if *input.Enabled != 0 && *input.Enabled != 1 {
			return nil, errors.New("enabled 只能是 0 或 1")
		}
		updates["enabled"] = *input.Enabled
		setting.Enabled = *input.Enabled
	}
	if input.ScheduleMode != nil {
		mode := strings.TrimSpace(*input.ScheduleMode)
		if mode != ScheduleDaily && mode != ScheduleInterval {
			return nil, errors.New("scheduleMode 只能是 daily 或 interval")
		}
		updates["schedule_mode"] = mode
		setting.ScheduleMode = mode
	}
	if input.DailyTime != nil {
		value := strings.TrimSpace(*input.DailyTime)
		if _, parseErr := time.ParseInLocation("15:04", value, model.Location()); parseErr != nil {
			return nil, errors.New("dailyTime 格式必须是 HH:MM")
		}
		updates["daily_time"] = value
		setting.DailyTime = value
	}
	if input.IntervalMinutes != nil {
		value := *input.IntervalMinutes
		if value < 5 || value > 10080 {
			return nil, errors.New("intervalMinutes 必须在 5 到 10080 之间")
		}
		updates["interval_minutes"] = value
		setting.IntervalMinutes = value
	}
	if input.IncludeMainSite != nil {
		if *input.IncludeMainSite != 0 && *input.IncludeMainSite != 1 {
			return nil, errors.New("includeMainSite 只能是 0 或 1")
		}
		updates["include_main_site"] = *input.IncludeMainSite
		setting.IncludeMainSite = *input.IncludeMainSite
	}

	if err := s.db.WithContext(ctx).Table("sys_indexnow_setting").Where("id = 1").Updates(updates).Error; err != nil {
		return nil, err
	}
	setting.UpdateTime = model.Now()
	return setting, nil
}

func (s *Service) isRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Service) setRunning(value bool) {
	s.mu.Lock()
	s.running = value
	s.mu.Unlock()
}

// ActiveDomains returns every domain that should be submitted.
func (s *Service) ActiveDomains(ctx context.Context) ([]Domain, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("indexnow: database is not configured")
	}
	var list []Domain
	err := s.db.WithContext(ctx).Raw(`SELECT d.id, d.domain, d.reseller_id, m.email AS member_email
		FROM sys_reseller_domain d
		JOIN sys_reseller_profile p ON p.id = d.reseller_id
		LEFT JOIN sys_member m ON m.id = p.member_id
		WHERE d.deleted = 0 AND d.status = 'active' AND d.verification_status = 'verified'
		  AND p.deleted = 0 AND p.status = 'active' AND p.indexnow_enabled = 1
		ORDER BY d.id ASC`).Scan(&list).Error
	if err != nil {
		return nil, err
	}

	setting, err := s.setting(ctx)
	if err != nil {
		return nil, err
	}
	if setting.IncludeMainSite != 1 {
		return list, nil
	}
	mainHosts, err := s.MainHosts(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(list)+len(mainHosts))
	for _, domain := range list {
		seen[strings.ToLower(domain.Domain)] = struct{}{}
	}
	for _, host := range mainHosts {
		if _, ok := seen[host]; ok {
			continue
		}
		seen[host] = struct{}{}
		list = append(list, Domain{Domain: host})
	}
	return list, nil
}

// MainHosts returns the normalized main-site hosts selected for submission.
func (s *Service) MainHosts(ctx context.Context) ([]string, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("indexnow: database is not configured")
	}
	seen := make(map[string]struct{})
	hosts := make([]string, 0, 2)
	add := func(value string) {
		host := normalizeMainHost(value)
		if host == "" {
			return
		}
		if _, ok := seen[host]; ok {
			return
		}
		seen[host] = struct{}{}
		hosts = append(hosts, host)
	}
	if s.cfg != nil {
		for _, host := range s.cfg.Reseller.MainHosts {
			add(host)
		}
	}
	var row struct {
		WebsiteDomain *string `gorm:"column:website_domain"`
	}
	err := s.db.WithContext(ctx).Table("sys_store_setting").
		Select("website_domain").Where("id = 1").Take(&row).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if row.WebsiteDomain != nil {
		add(*row.WebsiteDomain)
	}
	return hosts, nil
}

func normalizeMainHost(value string) string {
	raw := strings.TrimSpace(strings.ToLower(value))
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") && !strings.HasPrefix(raw, "//") {
		raw = "//" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(parsed.Hostname(), ".")
}

// SetResellerEnabled toggles the per-reseller switch.
func (s *Service) SetResellerEnabled(ctx context.Context, resellerID, tenantID, enabled int) error {
	if enabled != 0 && enabled != 1 {
		return errors.New("enabled 只能是 0 或 1")
	}
	result := s.db.WithContext(ctx).Table("sys_reseller_profile").
		Where("id = ? AND tenant_id = ? AND deleted = 0", resellerID, tenantID).
		Updates(map[string]any{
			"indexnow_enabled": enabled,
			"update_time":      model.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		// MySQL reports 0 changed rows when the value is unchanged, so check
		// existence explicitly instead of treating it as "not found".
		var count int64
		if err := s.db.WithContext(ctx).Table("sys_reseller_profile").
			Where("id = ? AND tenant_id = ? AND deleted = 0", resellerID, tenantID).
			Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}
	}
	return nil
}

// LatestRun returns the most recent batch, or nil when none exists.
func (s *Service) LatestRun(ctx context.Context) (*model.IndexNowRun, error) {
	var run model.IndexNowRun
	err := s.db.WithContext(ctx).Order("id DESC").Take(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// ListRuns returns a page of batches, newest first.
func (s *Service) ListRuns(ctx context.Context, page, limit int) ([]model.IndexNowRun, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	base := s.db.WithContext(ctx).Table("sys_indexnow_run")
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.IndexNowRun
	err := base.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Scan(&list).Error
	return list, total, err
}

// ListLogs returns per-domain results for a batch. runID=0 means the latest run.
func (s *Service) ListLogs(ctx context.Context, runID int64, domain string, success *int, page, limit int) ([]model.IndexNowLog, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	if runID <= 0 {
		latest, err := s.LatestRun(ctx)
		if err != nil {
			return nil, 0, err
		}
		if latest == nil {
			return []model.IndexNowLog{}, 0, nil
		}
		runID = latest.Id
	}

	base := s.db.WithContext(ctx).Table("sys_indexnow_log l").
		Joins("LEFT JOIN sys_reseller_profile p ON p.id = l.reseller_id").
		Joins("LEFT JOIN sys_member m ON m.id = p.member_id").
		Where("l.run_id = ?", runID)
	if keyword := strings.TrimSpace(domain); keyword != "" {
		base = base.Where("l.domain LIKE ?", "%"+keyword+"%")
	}
	if success != nil {
		base = base.Where("l.success = ?", *success)
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.IndexNowLog
	err := base.Select("l.*, m.email AS member_email").
		Order("l.id ASC").
		Offset((page - 1) * limit).Limit(limit).
		Scan(&list).Error
	return list, total, err
}

// StartRun creates a run row and executes it asynchronously. Manual and
// scheduled runs share the same code path; both require the global switch on.
func (s *Service) StartRun(ctx context.Context, trigger string) (*model.IndexNowRun, error) {
	if !s.configured() {
		return nil, errors.New("IndexNow 未配置 INDEXNOW_STOREFRONT_URL / INDEXNOW_SECRET")
	}
	setting, err := s.setting(ctx)
	if err != nil {
		return nil, err
	}
	if setting.Enabled != 1 {
		return nil, ErrDisabled
	}

	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil, ErrRunning
	}
	s.running = true
	s.mu.Unlock()

	release := func() {}
	if s.redis != nil {
		owner := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
		acquired, lockErr := s.redis.SetNX(context.Background(), indexNowLockKey, owner, indexNowLockTTL).Result()
		switch {
		case lockErr != nil:
			// Redis down: keep the in-process lock so manual runs still work.
			slog.Warn("indexnow: redis lock unavailable, using in-process lock", "error", lockErr)
		case !acquired:
			s.setRunning(false)
			return nil, ErrRunning
		default:
			stopRenew := make(chan struct{})
			go s.renewLock(owner, stopRenew)
			release = func() {
				close(stopRenew)
				// Only delete the lock if we still own it; a long run may have
				// outlived the TTL and another instance may own it now.
				script := `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
				_ = s.redis.Eval(context.Background(), script, []string{indexNowLockKey}, owner).Err()
			}
		}
	}

	domains, err := s.ActiveDomains(ctx)
	if err != nil {
		release()
		s.setRunning(false)
		return nil, err
	}

	now := model.Now()
	run := &model.IndexNowRun{
		TriggerType: trigger,
		Status:      StatusRunning,
		Total:       len(domains),
		StartedAt:   now,
		CreateTime:  now,
	}
	if err := s.db.WithContext(ctx).Create(run).Error; err != nil {
		release()
		s.setRunning(false)
		return nil, err
	}
	if err := s.db.WithContext(ctx).Table("sys_indexnow_setting").Where("id = 1").
		Updates(map[string]any{"last_run_at": now, "update_time": now}).Error; err != nil {
		slog.Warn("indexnow: update last_run_at failed", "error", err)
	}

	go func() {
		defer release()
		defer s.setRunning(false)
		s.execute(context.Background(), run, domains)
	}()

	return run, nil
}

func (s *Service) execute(ctx context.Context, run *model.IndexNowRun, domains []Domain) {
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error("indexnow: run panicked", "runId", run.Id, "panic", recovered)
			_ = s.db.WithContext(ctx).Table("sys_indexnow_run").Where("id = ?", run.Id).
				Updates(map[string]any{
					"status":      StatusFailed,
					"finished_at": model.Now(),
					"message":     "任务异常中断",
				}).Error
		}
	}()

	successCount := 0
	failedCount := 0

	timeout := 60 * time.Second
	if s.cfg != nil && s.cfg.IndexNow.RequestTimeoutSeconds > 0 {
		timeout = time.Duration(s.cfg.IndexNow.RequestTimeoutSeconds) * time.Second
	}

	for _, domain := range domains {
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		submitted, err := s.submitDomain(callCtx, domain.Domain)
		cancel()

		ok := err == nil
		if ok {
			successCount++
		} else {
			failedCount++
			slog.Warn("indexnow: submit domain failed", "domain", domain.Domain, "error", err)
		}

		message := "已提交，等待平台处理"
		if err != nil {
			message = truncate(err.Error(), maxLogLength)
		}
		var resellerID *int
		if domain.ResellerId > 0 {
			id := domain.ResellerId
			resellerID = &id
		}
		logRow := &model.IndexNowLog{
			RunId:      run.Id,
			Domain:     domain.Domain,
			ResellerId: resellerID,
			Success:    boolToInt(ok),
			Submitted:  submitted,
			Message:    &message,
			CreateTime: model.Now(),
		}
		if logErr := s.db.WithContext(ctx).Create(logRow).Error; logErr != nil {
			slog.Warn("indexnow: save log failed", "domain", domain.Domain, "error", logErr)
		}

		if updateErr := s.db.WithContext(ctx).Table("sys_indexnow_run").Where("id = ?", run.Id).
			Updates(map[string]any{"success": successCount, "failed": failedCount}).Error; updateErr != nil {
			slog.Warn("indexnow: update run progress failed", "runId", run.Id, "error", updateErr)
		}
	}

	status := StatusSuccess
	switch {
	case successCount == 0 && failedCount > 0:
		status = StatusFailed
	case failedCount > 0:
		status = StatusPartial
	}
	message := fmt.Sprintf("成功 %d 个，失败 %d 个", successCount, failedCount)
	if err := s.db.WithContext(ctx).Table("sys_indexnow_run").Where("id = ?", run.Id).
		Updates(map[string]any{
			"status":      status,
			"success":     successCount,
			"failed":      failedCount,
			"finished_at": model.Now(),
			"message":     message,
		}).Error; err != nil {
		slog.Error("indexnow: finish run failed", "runId", run.Id, "error", err)
	}

	s.cleanupOldData(ctx)
}

func (s *Service) submitDomain(ctx context.Context, domain string) (int, error) {
	endpoint := strings.TrimRight(s.cfg.IndexNow.StorefrontURL, "/") + "/api/indexnow/submit"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader("{}"))
	if err != nil {
		return 0, err
	}
	req.Host = domain
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-indexnow-secret", s.cfg.IndexNow.Secret)
	req.Header.Set("X-Forwarded-Host", domain)
	req.Header.Set("X-Forwarded-Proto", "https")

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(string(body), maxLogLength))
	}

	var payload struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    *struct {
			Host      string `json:"host"`
			Submitted int    `json:"submitted"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, fmt.Errorf("解析响应失败: %s", truncate(string(body), maxLogLength))
	}
	if payload.Code != 0 {
		return 0, fmt.Errorf("code %d: %s", payload.Code, payload.Message)
	}
	if payload.Data == nil {
		return 0, nil
	}
	// A globally configured NUXT_PUBLIC_SITE_URL makes the storefront submit
	// the main site instead of the requested tenant. Surface that as a failure.
	if payload.Data.Host != "" && !strings.EqualFold(payload.Data.Host, domain) {
		return 0, fmt.Errorf("提交域名不匹配: 期望 %s，实际 %s（请检查 NUXT_PUBLIC_SITE_URL）", domain, payload.Data.Host)
	}
	return payload.Data.Submitted, nil
}

func (s *Service) cleanupOldData(ctx context.Context) {
	cutoff := time.Now().In(model.Location()).AddDate(0, 0, -90)
	if err := s.db.WithContext(ctx).Exec("DELETE FROM sys_indexnow_log WHERE create_time < ?", cutoff).Error; err != nil {
		slog.Warn("indexnow: cleanup logs failed", "error", err)
	}
	if err := s.db.WithContext(ctx).Exec("DELETE FROM sys_indexnow_run WHERE create_time < ?", cutoff).Error; err != nil {
		slog.Warn("indexnow: cleanup runs failed", "error", err)
	}
}

// StartScheduler runs the due-check loop. It marks interrupted runs as failed
// first, then checks every PollSeconds whether the configured schedule is due.
func (s *Service) StartScheduler(ctx context.Context) {
	if s == nil || s.db == nil {
		return
	}
	s.reapStaleRuns(ctx, 2*time.Minute)
	if !s.configured() {
		slog.Warn("indexnow: scheduler disabled because INDEXNOW_STOREFRONT_URL/INDEXNOW_SECRET is not configured")
		return
	}

	poll := 60 * time.Second
	if s.cfg.IndexNow.PollSeconds > 0 {
		poll = time.Duration(s.cfg.IndexNow.PollSeconds) * time.Second
	}
	if poll < 15*time.Second {
		poll = 15 * time.Second
	}

	go func() {
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		// Do not run immediately at startup: give the storefront/API time to
		// come up before burning a scheduled slot on a transient failure.
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.tick(ctx)
			}
		}
	}()
}

func (s *Service) tick(ctx context.Context) {
	s.reapStaleRuns(ctx, 15*time.Minute)
	setting, err := s.setting(ctx)
	if err != nil {
		slog.Warn("indexnow: load setting failed", "error", err)
		return
	}
	if setting.Enabled != 1 || s.isRunning() {
		return
	}
	if !IsDue(setting, time.Now().In(model.Location())) {
		return
	}
	if _, err := s.StartRun(ctx, TriggerSchedule); err != nil && !errors.Is(err, ErrRunning) {
		slog.Warn("indexnow: scheduled run failed", "error", err)
	}
}

// reapStaleRuns marks abandoned running rows as failed. It is safe with
// multiple instances: when the distributed lock exists, another instance is
// actively running and nothing is touched.
func (s *Service) reapStaleRuns(ctx context.Context, minAge time.Duration) {
	if s.isRunning() {
		return
	}
	if s.redis != nil {
		if count, err := s.redis.Exists(ctx, indexNowLockKey).Result(); err == nil && count > 0 {
			return
		}
	}
	cutoff := time.Now().In(model.Location()).Add(-minAge)
	result := s.db.WithContext(ctx).Table("sys_indexnow_run").
		Where("status = ? AND started_at IS NOT NULL AND started_at < ?", StatusRunning, cutoff).
		Updates(map[string]any{
			"status":      StatusFailed,
			"finished_at": model.Now(),
			"message":     "任务中断",
		})
	if result.Error != nil {
		slog.Warn("indexnow: reap stale runs failed", "error", result.Error)
	}
}

// renewLock keeps the distributed lock alive for the duration of a long run.
func (s *Service) renewLock(owner string, stop <-chan struct{}) {
	ticker := time.NewTicker(indexNowLockRenew)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			script := `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("expire", KEYS[1], ARGV[2]) else return 0 end`
			_ = s.redis.Eval(context.Background(), script, []string{indexNowLockKey},
				owner, int(indexNowLockTTL.Seconds())).Err()
		}
	}
}

// IsDue reports whether the configured schedule should start a run now.
func IsDue(setting *model.IndexNowSetting, now time.Time) bool {
	if setting == nil || setting.Enabled != 1 {
		return false
	}
	loc := model.Location()
	now = now.In(loc)

	var last time.Time
	if setting.LastRunAt != nil {
		last = setting.LastRunAt.Time.In(loc)
	}

	switch setting.ScheduleMode {
	case ScheduleInterval:
		interval := setting.IntervalMinutes
		if interval <= 0 {
			interval = 1440
		}
		return last.IsZero() || now.Sub(last) >= time.Duration(interval)*time.Minute
	case ScheduleDaily:
		target, err := time.ParseInLocation("15:04", setting.DailyTime, loc)
		if err != nil {
			return false
		}
		target = time.Date(now.Year(), now.Month(), now.Day(), target.Hour(), target.Minute(), 0, 0, loc)
		if now.Before(target) {
			return false
		}
		return last.IsZero() || last.Before(target)
	default:
		return false
	}
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}
