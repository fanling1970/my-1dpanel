package dto

import "time"

type SiteMonitorSearch struct {
	PageInfo
	Name string `json:"name"`
}

type SiteMonitorCreate struct {
	Name     string `json:"name" validate:"required,max=128"`
	URL      string `json:"url" validate:"required,max=512"`
	Interval int    `json:"interval" validate:"required,min=30,max=3600"`
	Timeout  int    `json:"timeout" validate:"required,min=1,max=60"`
	Enabled  bool   `json:"enabled"`
}

type SiteMonitorUpdate struct {
	ID       uint   `json:"id" validate:"required"`
	Name     string `json:"name" validate:"required,max=128"`
	URL      string `json:"url" validate:"required,max=512"`
	Interval int    `json:"interval" validate:"required,min=30,max=3600"`
	Timeout  int    `json:"timeout" validate:"required,min=1,max=60"`
	Enabled  bool   `json:"enabled"`
}

type SiteMonitorOperate struct {
	ID uint `json:"id" validate:"required"`
}

type SiteMonitorRecordSearch struct {
	PageInfo
	MonitorID uint `json:"monitorId" validate:"required"`
}

type SiteMonitorDTO struct {
	ID          uint       `json:"id"`
	Name        string     `json:"name"`
	URL         string     `json:"url"`
	Interval    int        `json:"interval"`
	Timeout     int        `json:"timeout"`
	Enabled     bool       `json:"enabled"`
	Status      string     `json:"status"`
	StatusCode  int        `json:"statusCode"`
	Latency     int64      `json:"latency"`
	Message     string     `json:"message"`
	LastCheckAt *time.Time `json:"lastCheckAt"`
	Total       int64      `json:"total"`
	Success     int64      `json:"success"`
	Uptime      float64    `json:"uptime"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type SiteMonitorRecordDTO struct {
	ID         uint      `json:"id"`
	MonitorID  uint      `json:"monitorId"`
	Success    bool      `json:"success"`
	StatusCode int       `json:"statusCode"`
	Latency    int64     `json:"latency"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"createdAt"`
}

type SiteMonitorLogSetting struct {
	Enabled           bool   `json:"enabled"`
	RetentionDays     int    `json:"retentionDays" validate:"required,min=1,max=365"`
	ExcludeStatus     string `json:"excludeStatus"`
	ExcludeExtensions string `json:"excludeExtensions"`
	ExcludeURIs       string `json:"excludeUris"`
	ExcludeIPs        string `json:"excludeIps"`
	ExcludeUserAgents string `json:"excludeUserAgents"`
	CDN               bool   `json:"cdn"`
}

type SiteMonitorLogStatsReq struct {
	Days      int  `json:"days"`
	WebsiteID uint `json:"websiteId"`
}

type SiteMonitorLogRequestSearch struct {
	PageInfo
	WebsiteID uint   `json:"websiteId"`
	Status    int    `json:"status"`
	IP        string `json:"ip"`
	URI       string `json:"uri"`
}

type SiteMonitorLogDay struct {
	Date      string `json:"date"`
	Requests  int64  `json:"requests"`
	Status4xx int64  `json:"status4xx"`
	Status5xx int64  `json:"status5xx"`
}

type SiteMonitorLogSite struct {
	Alias    string `json:"alias"`
	Requests int64  `json:"requests"`
}

type SiteMonitorLogOverview struct {
	TodayRequests int64                `json:"todayRequests"`
	Today4xx      int64                `json:"today4xx"`
	Today5xx      int64                `json:"today5xx"`
	TodayIPs      int64                `json:"todayIps"`
	Trend         []SiteMonitorLogDay  `json:"trend"`
	TopSites      []SiteMonitorLogSite `json:"topSites"`
}

type SiteMonitorLogKV struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type SiteMonitorLogStatus struct {
	Status int   `json:"status"`
	Count  int64 `json:"count"`
}

type SiteMonitorLogStats struct {
	Requests      int64                  `json:"requests"`
	Status4xx     int64                  `json:"status4xx"`
	Status5xx     int64                  `json:"status5xx"`
	Bytes         int64                  `json:"bytes"`
	TopURIs       []SiteMonitorLogKV     `json:"topUris"`
	TopStatus     []SiteMonitorLogStatus `json:"topStatus"`
	TopIPs        []SiteMonitorLogKV     `json:"topIps"`
	TopUserAgents []SiteMonitorLogKV     `json:"topUserAgents"`
	Trend         []SiteMonitorLogDay    `json:"trend"`
}

type SiteMonitorLogWebsite struct {
	ID    uint   `json:"id"`
	Alias string `json:"alias"`
	Name  string `json:"name"`
}

type SiteMonitorLogDTO struct {
	ID           uint      `json:"id"`
	WebsiteID    uint      `json:"websiteId"`
	WebsiteAlias string    `json:"websiteAlias"`
	LogTime      time.Time `json:"logTime"`
	RemoteIP     string    `json:"remoteIp"`
	Method       string    `json:"method"`
	URI          string    `json:"uri"`
	Status       int       `json:"status"`
	Bytes        int64     `json:"bytes"`
	UserAgent    string    `json:"userAgent"`
	Referer      string    `json:"referer"`
}
