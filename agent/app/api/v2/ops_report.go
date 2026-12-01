package v2

import (
	"github.com/1Panel-dev/1Panel/agent/app/api/v2/helper"
	"github.com/gin-gonic/gin"
)

// @Tags OpsReport
// @Summary Get ops report summary
// @Success 200 {object} dto.OpsReportSummary
// @Security ApiKeyAuth
// @Security Timestamp
// @Router /ops-reports/summary [post]
func (b *BaseApi) OpsReportSummary(c *gin.Context) {
	summary, err := opsReportService.Summary()
	if err != nil {
		helper.InternalServer(c, err)
		return
	}
	helper.SuccessWithData(c, summary)
}
