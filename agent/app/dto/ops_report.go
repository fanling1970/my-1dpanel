package dto

import "time"

type OpsReportSummary struct {
	GeneratedAt  time.Time            `json:"generatedAt"`
	Hostname     string               `json:"hostname"`
	OS           string               `json:"os"`
	Arch         string               `json:"arch"`
	Version      string               `json:"version"`
	Counts       OpsReportCounts      `json:"counts"`
	SiteMonitors OpsSiteMonitorCounts `json:"siteMonitors"`
	RecentAlerts []OpsReportAlert     `json:"recentAlerts"`
}

type OpsReportCounts struct {
	Websites  int64 `json:"websites"`
	Databases int64 `json:"databases"`
	Apps      int64 `json:"apps"`
	Cronjobs  int64 `json:"cronjobs"`
}

type OpsSiteMonitorCounts struct {
	Total     int64 `json:"total"`
	Healthy   int64 `json:"healthy"`
	Unhealthy int64 `json:"unhealthy"`
}

type OpsReportAlert struct {
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	AlertDetail string    `json:"alertDetail"`
	CreatedAt   time.Time `json:"createdAt"`
}
