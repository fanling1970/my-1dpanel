package router

import (
	v2 "github.com/1Panel-dev/1Panel/agent/app/api/v2"
	"github.com/gin-gonic/gin"
)

type OpsReportRouter struct{}

func (o *OpsReportRouter) InitRouter(Router *gin.RouterGroup) {
	group := Router.Group("ops-reports")
	baseApi := v2.ApiGroupApp.BaseApi
	{
		group.POST("/summary", baseApi.OpsReportSummary)
	}
}
