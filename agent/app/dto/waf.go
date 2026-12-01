package dto

import "time"

type WafRuleSearch struct {
	PageInfo
	Kind string `json:"kind"`
	Type string `json:"type"`
	Rule string `json:"rule"`
}

type WafRuleCreate struct {
	Kind    string `json:"kind" validate:"required,oneof=black white"`
	Type    string `json:"type" validate:"required,oneof=ip url ua"`
	Rule    string `json:"rule" validate:"required,max=512"`
	Remark  string `json:"remark" validate:"max=255"`
	Enabled bool   `json:"enabled"`
}

type WafRuleUpdate struct {
	ID      uint   `json:"id" validate:"required"`
	Kind    string `json:"kind" validate:"required,oneof=black white"`
	Type    string `json:"type" validate:"required,oneof=ip url ua"`
	Rule    string `json:"rule" validate:"required,max=512"`
	Remark  string `json:"remark" validate:"max=255"`
	Enabled bool   `json:"enabled"`
}

type WafRuleOperate struct {
	ID uint `json:"id" validate:"required"`
}

type WafRuleToggle struct {
	ID      uint `json:"id" validate:"required"`
	Enabled bool `json:"enabled"`
}

type WafRuleDTO struct {
	ID        uint      `json:"id"`
	Kind      string    `json:"kind"`
	Type      string    `json:"type"`
	Rule      string    `json:"rule"`
	Remark    string    `json:"remark"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
}

type WafBlockLogSearch struct {
	PageInfo
	IP   string `json:"ip"`
	Rule string `json:"rule"`
}

type WafBlockLogDTO struct {
	ID           uint      `json:"id"`
	LogTime      time.Time `json:"logTime"`
	WebsiteAlias string    `json:"websiteAlias"`
	RemoteIP     string    `json:"remoteIp"`
	URI          string    `json:"uri"`
	Method       string    `json:"method"`
	UserAgent    string    `json:"userAgent"`
	RuleType     string    `json:"ruleType"`
	Rule         string    `json:"rule"`
	Action       string    `json:"action"`
}

type WafOverview struct {
	TotalRules   int64 `json:"totalRules"`
	EnabledRules int64 `json:"enabledRules"`
	BlackRules   int64 `json:"blackRules"`
	WhiteRules   int64 `json:"whiteRules"`
	BlockCount   int64 `json:"blockCount"`
}

type WafConfig struct {
	Content string `json:"content"`
}
