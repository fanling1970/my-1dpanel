package model

import "time"

// SiteMonitor 站点可用性监控，全部为免费自建功能。
type SiteMonitor struct {
	BaseModel

	Name        string     `gorm:"type:varchar(128);not null" json:"name"`
	URL         string     `gorm:"type:varchar(512);not null" json:"url"`
	Interval    int        `gorm:"type:integer;not null;default:60" json:"interval"`
	Timeout     int        `gorm:"type:integer;not null;default:10" json:"timeout"`
	Enabled     bool       `gorm:"type:boolean;default:true" json:"enabled"`
	Status      string     `gorm:"type:varchar(32);default:'pending'" json:"status"`
	StatusCode  int        `gorm:"type:integer" json:"statusCode"`
	Latency     int64      `gorm:"type:bigint" json:"latency"`
	Message     string     `gorm:"type:varchar(512)" json:"message"`
	LastCheckAt *time.Time `json:"lastCheckAt"`
	Total       int64      `gorm:"type:bigint;default:0" json:"total"`
	Success     int64      `gorm:"type:bigint;default:0" json:"success"`
}

// SiteMonitorRecord 每次探测的结果，用于历史与可用率统计。
type SiteMonitorRecord struct {
	BaseModel

	MonitorID  uint   `gorm:"index;not null" json:"monitorId"`
	Success    bool   `gorm:"type:boolean" json:"success"`
	StatusCode int    `gorm:"type:integer" json:"statusCode"`
	Latency    int64  `gorm:"type:bigint" json:"latency"`
	Message    string `gorm:"type:varchar(512)" json:"message"`
}
