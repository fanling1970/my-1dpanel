package service

import (
	"fmt"
	"strings"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/global"
)

type IWafService interface {
	PageRules(req dto.WafRuleSearch) (int64, []dto.WafRuleDTO, error)
	CreateRule(req dto.WafRuleCreate) error
	UpdateRule(req dto.WafRuleUpdate) error
	DeleteRule(id uint) error
	ToggleRule(req dto.WafRuleToggle) error
	Overview() (dto.WafOverview, error)
	BlockLogs(req dto.WafBlockLogSearch) (int64, []dto.WafBlockLogDTO, error)
	GenerateConfig() (string, error)
}

type WafService struct{}

func NewIWafService() IWafService {
	return &WafService{}
}

func (s *WafService) PageRules(req dto.WafRuleSearch) (int64, []dto.WafRuleDTO, error) {
	query := global.DB.Model(&model.WafRule{})
	if req.Kind != "" {
		query = query.Where("kind = ?", req.Kind)
	}
	if req.Type != "" {
		query = query.Where("type = ?", req.Type)
	}
	if strings.TrimSpace(req.Rule) != "" {
		query = query.Where("rule LIKE ?", "%"+strings.TrimSpace(req.Rule)+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rules []model.WafRule
	if err := query.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&rules).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.WafRuleDTO, 0, len(rules))
	for _, rule := range rules {
		items = append(items, dto.WafRuleDTO{
			ID:        rule.ID,
			Kind:      rule.Kind,
			Type:      rule.Type,
			Rule:      rule.Rule,
			Remark:    rule.Remark,
			Enabled:   rule.Enabled,
			CreatedAt: rule.CreatedAt,
		})
	}
	return total, items, nil
}

func (s *WafService) CreateRule(req dto.WafRuleCreate) error {
	return global.DB.Create(&model.WafRule{
		Kind:    req.Kind,
		Type:    req.Type,
		Rule:    strings.TrimSpace(req.Rule),
		Remark:  strings.TrimSpace(req.Remark),
		Enabled: req.Enabled,
	}).Error
}

func (s *WafService) UpdateRule(req dto.WafRuleUpdate) error {
	var rule model.WafRule
	if err := global.DB.First(&rule, req.ID).Error; err != nil {
		return err
	}
	return global.DB.Model(&model.WafRule{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"kind":    req.Kind,
		"type":    req.Type,
		"rule":    strings.TrimSpace(req.Rule),
		"remark":  strings.TrimSpace(req.Remark),
		"enabled": req.Enabled,
	}).Error
}

func (s *WafService) DeleteRule(id uint) error {
	return global.DB.Delete(&model.WafRule{}, id).Error
}

func (s *WafService) ToggleRule(req dto.WafRuleToggle) error {
	return global.DB.Model(&model.WafRule{}).Where("id = ?", req.ID).Update("enabled", req.Enabled).Error
}

func (s *WafService) Overview() (dto.WafOverview, error) {
	var result dto.WafOverview
	if err := global.DB.Model(&model.WafRule{}).Count(&result.TotalRules).Error; err != nil {
		return result, err
	}
	global.DB.Model(&model.WafRule{}).Where("enabled = ?", true).Count(&result.EnabledRules)
	global.DB.Model(&model.WafRule{}).Where("kind = ?", "black").Count(&result.BlackRules)
	global.DB.Model(&model.WafRule{}).Where("kind = ?", "white").Count(&result.WhiteRules)
	global.DB.Model(&model.WafBlockLog{}).Count(&result.BlockCount)
	return result, nil
}

func (s *WafService) BlockLogs(req dto.WafBlockLogSearch) (int64, []dto.WafBlockLogDTO, error) {
	query := global.DB.Model(&model.WafBlockLog{})
	if strings.TrimSpace(req.IP) != "" {
		query = query.Where("remote_ip LIKE ?", "%"+strings.TrimSpace(req.IP)+"%")
	}
	if strings.TrimSpace(req.Rule) != "" {
		query = query.Where("rule LIKE ?", "%"+strings.TrimSpace(req.Rule)+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var logs []model.WafBlockLog
	if err := query.Order("log_time DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&logs).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.WafBlockLogDTO, 0, len(logs))
	for _, item := range logs {
		items = append(items, dto.WafBlockLogDTO{
			ID:           item.ID,
			LogTime:      item.LogTime,
			WebsiteAlias: item.WebsiteAlias,
			RemoteIP:     item.RemoteIP,
			URI:          item.URI,
			Method:       item.Method,
			UserAgent:    item.UserAgent,
			RuleType:     item.RuleType,
			Rule:         item.Rule,
			Action:       item.Action,
		})
	}
	return total, items, nil
}

func (s *WafService) GenerateConfig() (string, error) {
	var rules []model.WafRule
	if err := global.DB.Where("enabled = ?", true).Order("type ASC, id ASC").Find(&rules).Error; err != nil {
		return "", err
	}
	var blackIPs, whiteIPs, blackURLs, whiteURLs, blackUAs, whiteUAs []string
	for _, rule := range rules {
		value := escapeNginxValue(rule.Rule)
		switch rule.Kind {
		case "white":
			switch rule.Type {
			case "ip":
				whiteIPs = append(whiteIPs, value)
			case "url":
				whiteURLs = append(whiteURLs, value)
			case "ua":
				whiteUAs = append(whiteUAs, value)
			}
		default:
			switch rule.Type {
			case "ip":
				blackIPs = append(blackIPs, value)
			case "url":
				blackURLs = append(blackURLs, value)
			case "ua":
				blackUAs = append(blackUAs, value)
			}
		}
	}

	var builder strings.Builder
	builder.WriteString("# 1Panel WAF 黑白名单配置（自动生成，请勿手工修改本文件）\n")
	builder.WriteString("# 使用方法：将 geo 段放入 http 块，其余规则放入需要防护的 server 块，然后 reload OpenResty。\n")
	builder.WriteString("# 本版本仅生成配置，不会自动写入或重载线上配置。\n\n")
	builder.WriteString("http {\n")
	builder.WriteString("    geo $waf_ip_black {\n        default 0;\n")
	for _, ip := range blackIPs {
		builder.WriteString(fmt.Sprintf("        %s 1;\n", ip))
	}
	builder.WriteString("    }\n")
	builder.WriteString(fmt.Sprintf("    map $http_user_agent $waf_ua_black {\n        default 0;\n"))
	for _, ua := range blackUAs {
		builder.WriteString(fmt.Sprintf("        ~*%s 1;\n", ua))
	}
	builder.WriteString("    }\n}\n\n")
	builder.WriteString("server {\n")
	for _, ip := range whiteIPs {
		builder.WriteString(fmt.Sprintf("    allow %s;\n", ip))
	}
	builder.WriteString("    if ($waf_ip_black) { return 403; }\n")
	builder.WriteString("    if ($waf_ua_black) { return 403; }\n")
	for _, url := range blackURLs {
		builder.WriteString(fmt.Sprintf("    if ($request_uri ~* \"%s\") { return 403; }\n", url))
	}
	builder.WriteString("}\n")
	if len(whiteURLs) > 0 || len(whiteUAs) > 0 {
		builder.WriteString("\n# 白名单 URL / UA 需按业务顺序放行，请结合站点配置调整：\n")
		for _, url := range whiteURLs {
			builder.WriteString(fmt.Sprintf("# allow url: %s\n", url))
		}
		for _, ua := range whiteUAs {
			builder.WriteString(fmt.Sprintf("# allow user-agent: %s\n", ua))
		}
	}
	return builder.String(), nil
}

func escapeNginxValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return value
}
