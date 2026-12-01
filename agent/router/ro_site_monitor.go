package router

import (
	v2 "github.com/1Panel-dev/1Panel/agent/app/api/v2"
	"github.com/gin-gonic/gin"
)

type SiteMonitorRouter struct{}

func (s *SiteMonitorRouter) InitRouter(Router *gin.RouterGroup) {
	group := Router.Group("site-monitors")
	baseApi := v2.ApiGroupApp.BaseApi
	{
		group.POST("/search", baseApi.PageSiteMonitors)
		group.POST("", baseApi.CreateSiteMonitor)
		group.POST("/update", baseApi.UpdateSiteMonitor)
		group.POST("/del", baseApi.DeleteSiteMonitor)
		group.POST("/check", baseApi.CheckSiteMonitor)
		group.POST("/records", baseApi.PageSiteMonitorRecords)
		group.GET("/log/setting", baseApi.GetSiteMonitorLogSetting)
		group.POST("/log/setting", baseApi.UpdateSiteMonitorLogSetting)
		group.GET("/log/overview", baseApi.GetSiteMonitorLogOverview)
		group.POST("/log/stats", baseApi.GetSiteMonitorLogStats)
		group.POST("/log/requests", baseApi.PageSiteMonitorLogRequests)
		group.POST("/log/collect", baseApi.CollectSiteMonitorLogs)
		group.GET("/log/websites", baseApi.GetSiteMonitorLogWebsites)
	}
}
