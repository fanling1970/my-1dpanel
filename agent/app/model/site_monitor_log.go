package model

import "time"

type SiteMonitorLogSetting struct {
	ID                uint   `gorm:"primaryKey" json:"id"`
	Enabled           bool   `gorm:"type:boolean;default:true" json:"enabled"`
	RetentionDays     int    `gorm:"type:integer;default:180" json:"retentionDays"`
	ExcludeStatus     string `gorm:"type:varchar(255)" json:"excludeStatus"`
	ExcludeExtensions string `gorm:"type:varchar(512)" json:"excludeExtensions"`
	ExcludeUris       string `gorm:"type:text" json:"excludeUris"`
	ExcludeIps        string `gorm:"type:text" json:"excludeIps"`
	ExcludeUserAgents string `gorm:"type:text" json:"excludeUserAgents"`
	CDN               bool   `gorm:"type:boolean;default:false" json:"cdn"`
}

func (SiteMonitorLogSetting) TableName() string {
	return "site_monitor_log_settings"
}

type SiteMonitorLogOffset struct {
	BaseModel
	WebsiteID uint   `gorm:"index" json:"websiteId"`
	LogPath   string `gorm:"type:varchar(512)" json:"logPath"`
	Offset    int64  `gorm:"type:bigint;default:0" json:"offset"`
	FileSize  int64  `gorm:"type:bigint;default:0" json:"fileSize"`
}

func (SiteMonitorLogOffset) TableName() string {
	return "site_monitor_log_offsets"
}

type SiteMonitorRequestLog struct {
	BaseModel
	WebsiteID     uint      `gorm:"index" json:"websiteId"`
	WebsiteAlias  string    `gorm:"type:varchar(128)" json:"websiteAlias"`
	LogTime       time.Time `gorm:"index" json:"logTime"`
	RemoteIP      string    `gorm:"type:varchar(128);index" json:"remoteIp"`
	Method        string    `gorm:"type:varchar(16)" json:"method"`
	URI           string    `gorm:"type:varchar(1024)" json:"uri"`
	Status        int       `gorm:"index" json:"status"`
	Bytes         int64     `gorm:"type:bigint;default:0" json:"bytes"`
	UserAgent     string    `gorm:"type:varchar(512)" json:"userAgent"`
	Referer       string    `gorm:"type:varchar(512)" json:"referer"`
	XForwardedFor string    `gorm:"type:varchar(256)" json:"xForwardedFor"`
}

func (SiteMonitorRequestLog) TableName() string {
	return "site_monitor_request_logs"
}
