package model

import "time"

// TamperRule 网站防篡改规则：对指定目录做哈希基线，后续检测新增/修改/删除。
type TamperRule struct {
	BaseModel

	Name         string     `gorm:"type:varchar(128);not null" json:"name"`
	Path         string     `gorm:"type:varchar(512);not null" json:"path"`
	Type         string     `gorm:"type:varchar(32);default:'directory'" json:"type"`
	WebsiteID    uint       `gorm:"default:0" json:"websiteId"`
	WebsiteAlias string     `gorm:"type:varchar(128)" json:"websiteAlias"`
	Enabled      bool       `gorm:"type:boolean;default:true" json:"enabled"`
	Status       string     `gorm:"type:varchar(32);default:'pending'" json:"status"`
	Baseline     string     `gorm:"type:longText" json:"-"`
	FileCount    int        `gorm:"type:integer;default:0" json:"fileCount"`
	TotalProtect int        `gorm:"type:integer;default:0" json:"totalProtect"`
	TodayProtect int        `gorm:"type:integer;default:0" json:"todayProtect"`
	ProtectDate  string     `gorm:"type:varchar(10);default:''" json:"-"`
	BackupSize   int64      `gorm:"type:bigint;default:0" json:"backupSize"`
	BackedUp     int        `gorm:"type:integer;default:0" json:"backedUp"`
	Unbacked     int        `gorm:"type:integer;default:0" json:"unbacked"`
	LastCheckAt  *time.Time `json:"lastCheckAt"`
}

type TamperRecord struct {
	BaseModel

	RuleID uint   `gorm:"index;not null" json:"ruleId"`
	Path   string `gorm:"type:varchar(512);not null" json:"path"`
	Action string `gorm:"type:varchar(32);not null" json:"action"`
}
