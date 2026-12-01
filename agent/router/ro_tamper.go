package router

import (
	v2 "github.com/1Panel-dev/1Panel/agent/app/api/v2"
	"github.com/gin-gonic/gin"
)

type TamperRouter struct{}

func (t *TamperRouter) InitRouter(Router *gin.RouterGroup) {
	group := Router.Group("tamper")
	baseApi := v2.ApiGroupApp.BaseApi
	{
		group.POST("/search", baseApi.PageTamper)
		group.GET("/websites", baseApi.TamperWebsites)
		group.POST("", baseApi.CreateTamper)
		group.POST("/update", baseApi.UpdateTamper)
		group.POST("/del", baseApi.DeleteTamper)
		group.POST("/scan", baseApi.ScanTamper)
		group.POST("/records", baseApi.PageTamperRecords)
		group.POST("/restore/preview", baseApi.PreviewTamperRestore)
		group.POST("/restore", baseApi.RestoreTamper)
		group.POST("/usage", baseApi.TamperUsage)
		group.POST("/limit", baseApi.UpdateTamperLimit)
	}
}
