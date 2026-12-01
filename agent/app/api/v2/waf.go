package v2

import (
	"github.com/1Panel-dev/1Panel/agent/app/api/v2/helper"
	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/gin-gonic/gin"
)

// @Tags Waf
// @Summary Page WAF rules
// @Param request body dto.WafRuleSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/rules/search [post]
func (b *BaseApi) PageWafRules(c *gin.Context) {
	var req dto.WafRuleSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := wafService.PageRules(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}

// @Tags Waf
// @Summary Create WAF rule
// @Param request body dto.WafRuleCreate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/rules/create [post]
func (b *BaseApi) CreateWafRule(c *gin.Context) {
	var req dto.WafRuleCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := wafService.CreateRule(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Waf
// @Summary Update WAF rule
// @Param request body dto.WafRuleUpdate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/rules/update [post]
func (b *BaseApi) UpdateWafRule(c *gin.Context) {
	var req dto.WafRuleUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := wafService.UpdateRule(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Waf
// @Summary Delete WAF rule
// @Param request body dto.WafRuleOperate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/rules/delete [post]
func (b *BaseApi) DeleteWafRule(c *gin.Context) {
	var req dto.WafRuleOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := wafService.DeleteRule(req.ID); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Waf
// @Summary Toggle WAF rule
// @Param request body dto.WafRuleToggle true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/rules/toggle [post]
func (b *BaseApi) ToggleWafRule(c *gin.Context) {
	var req dto.WafRuleToggle
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := wafService.ToggleRule(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags Waf
// @Summary Get WAF overview
// @Success 200 {object} dto.WafOverview
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/overview [get]
func (b *BaseApi) GetWafOverview(c *gin.Context) {
	overview, err := wafService.Overview()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, overview)
}

// @Tags Waf
// @Summary Page WAF block logs
// @Param request body dto.WafBlockLogSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/block/logs [post]
func (b *BaseApi) PageWafBlockLogs(c *gin.Context) {
	var req dto.WafBlockLogSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := wafService.BlockLogs(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}

// @Tags Waf
// @Summary Generate WAF nginx config
// @Success 200 {object} dto.WafConfig
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /waf/config [get]
func (b *BaseApi) GetWafConfig(c *gin.Context) {
	content, err := wafService.GenerateConfig()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.WafConfig{Content: content})
}
