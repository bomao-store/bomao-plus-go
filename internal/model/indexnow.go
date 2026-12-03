package model

// IndexNowSetting mirrors sys_indexnow_setting. The table holds a single row
// (id=1) with the global batch-submission configuration.
type IndexNowSetting struct {
	Id              int        `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Enabled         int        `gorm:"column:enabled" json:"enabled"`
	ScheduleMode    string     `gorm:"column:schedule_mode" json:"scheduleMode"`
	DailyTime       string     `gorm:"column:daily_time" json:"dailyTime"`
	IntervalMinutes int        `gorm:"column:interval_minutes" json:"intervalMinutes"`
	IncludeMainSite int        `gorm:"column:include_main_site" json:"includeMainSite"`
	LastRunAt       *Timestamp `gorm:"column:last_run_at" json:"lastRunAt"`
	UpdateTime      *Timestamp `gorm:"column:update_time" json:"updateTime"`
}

func (IndexNowSetting) TableName() string { return "sys_indexnow_setting" }

// IndexNowRun mirrors sys_indexnow_run. One row represents one batch run.
type IndexNowRun struct {
	Id          int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	TriggerType string     `gorm:"column:trigger_type" json:"triggerType"`
	Status      string     `gorm:"column:status" json:"status"`
	Total       int        `gorm:"column:total" json:"total"`
	Success     int        `gorm:"column:success" json:"success"`
	Failed      int        `gorm:"column:failed" json:"failed"`
	StartedAt   *Timestamp `gorm:"column:started_at" json:"startedAt"`
	FinishedAt  *Timestamp `gorm:"column:finished_at" json:"finishedAt"`
	Message     *string    `gorm:"column:message" json:"message,omitempty"`
	CreateTime  *Timestamp `gorm:"column:create_time" json:"createTime"`
}

func (IndexNowRun) TableName() string { return "sys_indexnow_run" }

// IndexNowLog mirrors sys_indexnow_log. One row per submitted domain.
// MemberEmail is derived by a join, not a column.
type IndexNowLog struct {
	Id          int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	RunId       int64      `gorm:"column:run_id" json:"runId"`
	Domain      string     `gorm:"column:domain" json:"domain"`
	ResellerId  *int       `gorm:"column:reseller_id" json:"resellerId,omitempty"`
	MemberEmail *string    `gorm:"->" json:"memberEmail,omitempty"`
	Success     int        `gorm:"column:success" json:"success"`
	Submitted   int        `gorm:"column:submitted" json:"submitted"`
	Message     *string    `gorm:"column:message" json:"message,omitempty"`
	CreateTime  *Timestamp `gorm:"column:create_time" json:"createTime"`
}

func (IndexNowLog) TableName() string { return "sys_indexnow_log" }
