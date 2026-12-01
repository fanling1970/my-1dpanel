package v2

import (
	"github.com/1Panel-dev/1Panel/agent/app/api/v2/helper"
	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/gin-gonic/gin"
)

// @Tags SiteMonitor
// @Summary Page site monitors
// @Param request body dto.SiteMonitorSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/search [post]
func (b *BaseApi) PageSiteMonitors(c *gin.Context) {
	var req dto.SiteMonitorSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := siteMonitorService.Page(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}

// @Tags SiteMonitor
// @Summary Get access log setting
// @Success 200 {object} dto.SiteMonitorLogSetting
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/setting [get]
func (b *BaseApi) GetSiteMonitorLogSetting(c *gin.Context) {
	setting, err := siteMonitorService.LogSetting()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, setting)
}

// @Tags SiteMonitor
// @Summary Update access log setting
// @Param request body dto.SiteMonitorLogSetting true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/setting [post]
func (b *BaseApi) UpdateSiteMonitorLogSetting(c *gin.Context) {
	var req dto.SiteMonitorLogSetting
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := siteMonitorService.UpdateLogSetting(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags SiteMonitor
// @Summary Get access log overview
// @Success 200 {object} dto.SiteMonitorLogOverview
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/overview [get]
func (b *BaseApi) GetSiteMonitorLogOverview(c *gin.Context) {
	overview, err := siteMonitorService.LogOverview()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, overview)
}

// @Tags SiteMonitor
// @Summary Get access log stats
// @Param request body dto.SiteMonitorLogStatsReq true "request"
// @Success 200 {object} dto.SiteMonitorLogStats
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/stats [post]
func (b *BaseApi) GetSiteMonitorLogStats(c *gin.Context) {
	var req dto.SiteMonitorLogStatsReq
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	stats, err := siteMonitorService.LogStats(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, stats)
}

// @Tags SiteMonitor
// @Summary Page access log requests
// @Param request body dto.SiteMonitorLogRequestSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/requests [post]
func (b *BaseApi) PageSiteMonitorLogRequests(c *gin.Context) {
	var req dto.SiteMonitorLogRequestSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := siteMonitorService.LogRequests(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}

// @Tags SiteMonitor
// @Summary List websites with access log
// @Success 200 {array} dto.SiteMonitorLogWebsite
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/websites [get]
func (b *BaseApi) GetSiteMonitorLogWebsites(c *gin.Context) {
	items, err := siteMonitorService.LogWebsites()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, items)
}

// @Tags SiteMonitor
// @Summary Collect access logs now
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/log/collect [post]
func (b *BaseApi) CollectSiteMonitorLogs(c *gin.Context) {
	siteMonitorService.CollectLogs()
	helper.Success(c)
}

// @Tags SiteMonitor
// @Summary Create site monitor
// @Param request body dto.SiteMonitorCreate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors [post]
func (b *BaseApi) CreateSiteMonitor(c *gin.Context) {
	var req dto.SiteMonitorCreate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := siteMonitorService.Create(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags SiteMonitor
// @Summary Update site monitor
// @Param request body dto.SiteMonitorUpdate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/update [post]
func (b *BaseApi) UpdateSiteMonitor(c *gin.Context) {
	var req dto.SiteMonitorUpdate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := siteMonitorService.Update(req); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags SiteMonitor
// @Summary Delete site monitor
// @Param request body dto.SiteMonitorOperate true "request"
// @Success 200
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/del [post]
func (b *BaseApi) DeleteSiteMonitor(c *gin.Context) {
	var req dto.SiteMonitorOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	if err := siteMonitorService.Delete(req.ID); err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.Success(c)
}

// @Tags SiteMonitor
// @Summary Check site monitor now
// @Param request body dto.SiteMonitorOperate true "request"
// @Success 200 {object} dto.SiteMonitorDTO
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/check [post]
func (b *BaseApi) CheckSiteMonitor(c *gin.Context) {
	var req dto.SiteMonitorOperate
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	item, err := siteMonitorService.Check(req.ID)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, item)
}

// @Tags SiteMonitor
// @Summary Page site monitor records
// @Param request body dto.SiteMonitorRecordSearch true "request"
// @Success 200 {object} dto.PageResult
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /site-monitors/records [post]
func (b *BaseApi) PageSiteMonitorRecords(c *gin.Context) {
	var req dto.SiteMonitorRecordSearch
	if err := helper.CheckBindAndValidate(&req, c); err != nil {
		return
	}
	total, items, err := siteMonitorService.PageRecords(req)
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, dto.PageResult{Total: total, Items: items})
}
