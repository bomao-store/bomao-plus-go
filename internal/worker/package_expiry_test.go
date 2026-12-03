package worker

import (
	"context"
	"testing"
	"time"

	"bomaos-admin-api-go/internal/model"
)

func TestExpiryCutoff(t *testing.T) {
	// 16:30 UTC is 00:30 on the next day in Asia/Shanghai.
	now := time.Date(2026, 11, 17, 16, 30, 0, 0, time.UTC)
	cutoff := ExpiryCutoff(now)

	if !cutoff.Equal(now) {
		t.Fatalf("cutoff is not the same instant: %v vs %v", cutoff, now)
	}
	if got, want := cutoff.Format("2006-01-02 15:04:05"), "2026-11-18 00:30:00"; got != want {
		t.Fatalf("cutoff local time = %q, want %q", got, want)
	}
	if name := cutoff.Location().String(); name != "Asia/Shanghai" && name != "CST" {
		t.Fatalf("cutoff location = %q, want Asia/Shanghai", name)
	}
}

func TestShouldExpire(t *testing.T) {
	now := time.Date(2026, 11, 18, 0, 0, 0, 0, model.Location())
	before := now.Add(-time.Second)
	equal := now
	after := now.Add(time.Second)

	cases := []struct {
		name     string
		isAgent  int
		expireAt *time.Time
		want     bool
	}{
		{name: "expired yesterday", isAgent: 1, expireAt: &before, want: true},
		{name: "expires exactly now", isAgent: 1, expireAt: &equal, want: true},
		{name: "expires in one second", isAgent: 1, expireAt: &after, want: false},
		{name: "already expired membership", isAgent: 2, expireAt: &before, want: false},
		{name: "non-agent", isAgent: 0, expireAt: &before, want: false},
		{name: "no expiry date", isAgent: 1, expireAt: nil, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ShouldExpire(tc.isAgent, tc.expireAt, now); got != tc.want {
				t.Fatalf("ShouldExpire(%d, %v, %v) = %v, want %v", tc.isAgent, tc.expireAt, now, got, tc.want)
			}
		})
	}
}

func TestNextMidnight(t *testing.T) {
	cases := []struct {
		name     string
		now      time.Time
		wantTime string
	}{
		{
			name:     "daytime UTC",
			now:      time.Date(2026, 11, 18, 2, 0, 0, 0, time.UTC), // 10:00 Shanghai
			wantTime: "2026-11-19 00:00:00",
		},
		{
			name:     "exactly midnight",
			now:      time.Date(2026, 11, 18, 0, 0, 0, 0, model.Location()),
			wantTime: "2026-11-19 00:00:00",
		},
		{
			name:     "one nanosecond before midnight",
			now:      time.Date(2026, 11, 18, 23, 59, 59, 999999999, model.Location()),
			wantTime: "2026-11-19 00:00:00",
		},
		{
			name:     "month rollover",
			now:      time.Date(2026, 11, 30, 12, 0, 0, 0, model.Location()),
			wantTime: "2026-12-01 00:00:00",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NextMidnight(tc.now)
			if formatted := got.Format("2006-01-02 15:04:05"); formatted != tc.wantTime {
				t.Fatalf("NextMidnight(%v) = %q, want %q", tc.now, formatted, tc.wantTime)
			}
			if got.Location() != model.Location() {
				t.Fatalf("NextMidnight location = %v, want %v", got.Location(), model.Location())
			}
		})
	}
}

func TestCheckAndExpireWithoutDatabase(t *testing.T) {
	worker := NewPackageExpiry(nil, nil)
	if _, err := worker.CheckAndExpire(context.Background(), time.Now()); err == nil {
		t.Fatal("CheckAndExpire with a nil database should fail")
	}
}

func TestNewPackageExpiryFromServiceNil(t *testing.T) {
	worker := NewPackageExpiryFromService(nil)
	if worker == nil {
		t.Fatal("NewPackageExpiryFromService(nil) returned nil")
	}
	if _, err := worker.CheckAndExpire(context.Background(), time.Now()); err == nil {
		t.Fatal("CheckAndExpire from a nil service should fail")
	}
}
