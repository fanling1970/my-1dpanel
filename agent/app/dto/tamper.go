package dto

import "time"

type TamperSearch struct {
	PageInfo
	Name string `json:"name"`
}

type TamperCreate struct {
	Name      string `json:"name" validate:"required,max=128"`
	Path      string `json:"path"`
	Type      string `json:"type" validate:"omitempty,oneof=website directory"`
	WebsiteID uint   `json:"websiteId"`
	Enabled   bool   `json:"enabled"`
}

type TamperUpdate struct {
	ID        uint   `json:"id" validate:"required"`
	Name      string `json:"name" validate:"required,max=128"`
	Path      string `json:"path"`
	Type      string `json:"type" validate:"omitempty,oneof=website directory"`
	WebsiteID uint   `json:"websiteId"`
	Enabled   bool   `json:"enabled"`
}

type TamperWebsiteOption struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Alias string `json:"alias"`
	Path  string `json:"path"`
}

type TamperOperate struct {
	ID uint `json:"id" validate:"required"`
}

type TamperRecordSearch struct {
	PageInfo
	RuleID uint `json:"ruleId" validate:"required"`
}

type TamperDTO struct {
	ID           uint       `json:"id"`
	Name         string     `json:"name"`
	Path         string     `json:"path"`
	Type         string     `json:"type"`
	WebsiteID    uint       `json:"websiteId"`
	WebsiteAlias string     `json:"websiteAlias"`
	Enabled      bool       `json:"enabled"`
	Status       string     `json:"status"`
	FileCount    int        `json:"fileCount"`
	TotalProtect int        `json:"totalProtect"`
	TodayProtect int        `json:"todayProtect"`
	BackupSize   int64      `json:"backupSize"`
	BackedUp     int        `json:"backedUp"`
	Unbacked     int        `json:"unbacked"`
	LastCheckAt  *time.Time `json:"lastCheckAt"`
	CreatedAt    time.Time  `json:"createdAt"`
}

type TamperChange struct {
	Path   string `json:"path"`
	Action string `json:"action"`
}

type TamperPreview struct {
	Changes     []TamperChange `json:"changes"`
	Restorable  int            `json:"restorable"`
	Deletable   int            `json:"deletable"`
	Unavailable int            `json:"unavailable"`
}

type TamperRestoreResult struct {
	Restored    int `json:"restored"`
	Deleted     int `json:"deleted"`
	Failed      int `json:"failed"`
	Unavailable int `json:"unavailable"`
}

type TamperUsage struct {
	UsedBytes int64 `json:"usedBytes"`
	LimitMB   int64 `json:"limitMB"`
}

type TamperLimitUpdate struct {
	LimitMB int64 `json:"limitMB" validate:"required,min=10,max=102400"`
}

type TamperRecordDTO struct {
	ID        uint      `json:"id"`
	RuleID    uint      `json:"ruleId"`
	Path      string    `json:"path"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"createdAt"`
}
