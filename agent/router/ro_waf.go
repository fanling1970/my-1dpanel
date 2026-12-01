package router

import (
	v2 "github.com/1Panel-dev/1Panel/agent/app/api/v2"
	"github.com/gin-gonic/gin"
)

type WafRouter struct{}

func (s *WafRouter) InitRouter(Router *gin.RouterGroup) {
	group := Router.Group("waf")
	baseApi := v2.ApiGroupApp.BaseApi
	{
		group.POST("/rules/search", baseApi.PageWafRules)
		group.POST("/rules/create", baseApi.CreateWafRule)
		group.POST("/rules/update", baseApi.UpdateWafRule)
		group.POST("/rules/delete", baseApi.DeleteWafRule)
		group.POST("/rules/toggle", baseApi.ToggleWafRule)
		group.GET("/overview", baseApi.GetWafOverview)
		group.POST("/block/logs", baseApi.PageWafBlockLogs)
		group.GET("/config", baseApi.GetWafConfig)
	}
}
