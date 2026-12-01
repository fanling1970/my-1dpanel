package model

import "time"

type WafRule struct {
	BaseModel
	Kind    string `gorm:"type:varchar(16);not null" json:"kind"`
	Type    string `gorm:"type:varchar(16);not null" json:"type"`
	Rule    string `gorm:"type:varchar(512);not null" json:"rule"`
	Remark  string `gorm:"type:varchar(255)" json:"remark"`
	Enabled bool   `gorm:"type:boolean;default:true" json:"enabled"`
}

func (WafRule) TableName() string {
	return "waf_rules"
}

type WafBlockLog struct {
	BaseModel
	LogTime      time.Time `gorm:"index" json:"logTime"`
	WebsiteAlias string    `gorm:"type:varchar(128)" json:"websiteAlias"`
	RemoteIP     string    `gorm:"type:varchar(128);index" json:"remoteIp"`
	URI          string    `gorm:"type:varchar(1024)" json:"uri"`
	Method       string    `gorm:"type:varchar(16)" json:"method"`
	UserAgent    string    `gorm:"type:varchar(512)" json:"userAgent"`
	RuleType     string    `gorm:"type:varchar(16)" json:"ruleType"`
	Rule         string    `gorm:"type:varchar(512)" json:"rule"`
	Action       string    `gorm:"type:varchar(16)" json:"action"`
}

func (WafBlockLog) TableName() string {
	return "waf_block_logs"
}
