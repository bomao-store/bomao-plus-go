package indexnow

import (
	"testing"
	"time"

	"bomaos-admin-api-go/internal/model"
)

func TestIsDueDaily(t *testing.T) {
	loc := model.Location()
	setting := &model.IndexNowSetting{
		Enabled:      1,
		ScheduleMode: ScheduleDaily,
		DailyTime:    "03:00",
	}

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, loc)
	if !IsDue(setting, now) {
		t.Fatal("expected a run when last_run_at is empty and the daily time has passed")
	}

	setting.LastRunAt = model.NewTimestamp(time.Date(2026, 12, 1, 3, 0, 0, 0, loc))
	if IsDue(setting, now) {
		t.Fatal("expected no run when today's run already happened")
	}

	setting.LastRunAt = model.NewTimestamp(time.Date(2026, 11, 30, 3, 0, 0, 0, loc))
	if !IsDue(setting, now) {
		t.Fatal("expected a catch-up run when the last run was before today's target")
	}

	setting.LastRunAt = nil
	beforeTarget := time.Date(2026, 12, 1, 2, 0, 0, 0, loc)
	if IsDue(setting, beforeTarget) {
		t.Fatal("expected no run before the configured daily time")
	}

	setting.Enabled = 0
	if IsDue(setting, now) {
		t.Fatal("expected no run when the feature is disabled")
	}
}

func TestIsDueInterval(t *testing.T) {
	loc := model.Location()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, loc)
	setting := &model.IndexNowSetting{
		Enabled:         1,
		ScheduleMode:    ScheduleInterval,
		IntervalMinutes: 60,
	}

	if !IsDue(setting, now) {
		t.Fatal("expected a run when last_run_at is empty")
	}

	setting.LastRunAt = model.NewTimestamp(now.Add(-30 * time.Minute))
	if IsDue(setting, now) {
		t.Fatal("expected no run before the interval elapsed")
	}

	setting.LastRunAt = model.NewTimestamp(now.Add(-61 * time.Minute))
	if !IsDue(setting, now) {
		t.Fatal("expected a run once the interval elapsed")
	}
}

func TestNormalizeMainHost(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"example.com", "example.com"},
		{"Example.COM", "example.com"},
		{"https://example.com/path", "example.com"},
		{"//www.example.com:443/", "www.example.com"},
		{"  shop.example.com.  ", "shop.example.com"},
		{"", ""},
	}
	for _, item := range cases {
		if got := normalizeMainHost(item.input); got != item.want {
			t.Fatalf("normalizeMainHost(%q) = %q, want %q", item.input, got, item.want)
		}
	}
}

func TestIsDueUnknownMode(t *testing.T) {
	setting := &model.IndexNowSetting{
		Enabled:      1,
		ScheduleMode: "unknown",
	}
	if IsDue(setting, time.Now()) {
		t.Fatal("expected no run for an unknown schedule mode")
	}
}
