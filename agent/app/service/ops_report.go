package service

import (
	"os"
	"runtime"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/constant"
	"github.com/1Panel-dev/1Panel/agent/global"
)

type IOpsReportService interface {
	Summary() (dto.OpsReportSummary, error)
}

type OpsReportService struct{}

func NewIOpsReportService() IOpsReportService {
	return &OpsReportService{}
}

func (s *OpsReportService) Summary() (dto.OpsReportSummary, error) {
	var summary dto.OpsReportSummary
	summary.GeneratedAt = time.Now()
	summary.Hostname, _ = os.Hostname()
	summary.OS = runtime.GOOS
	summary.Arch = runtime.GOARCH
	var version model.Setting
	_ = global.DB.Where("key = ?", "SystemVersion").First(&version).Error
	summary.Version = version.Value

	_ = global.DB.Model(&model.Website{}).Count(&summary.Counts.Websites).Error
	_ = global.DB.Model(&model.Database{}).Count(&summary.Counts.Databases).Error
	_ = global.DB.Model(&model.AppInstall{}).Count(&summary.Counts.Apps).Error
	_ = global.DB.Model(&model.Cronjob{}).Where("status = ?", constant.StatusEnable).Count(&summary.Counts.Cronjobs).Error

	_ = global.DB.Model(&model.SiteMonitor{}).Count(&summary.SiteMonitors.Total).Error
	_ = global.DB.Model(&model.SiteMonitor{}).Where("status = ?", "healthy").Count(&summary.SiteMonitors.Healthy).Error
	_ = global.DB.Model(&model.SiteMonitor{}).Where("status = ?", "unhealthy").Count(&summary.SiteMonitors.Unhealthy).Error

	var alerts []model.AlertLog
	if err := global.AlertDB.Order("id DESC").Limit(10).Find(&alerts).Error; err != nil {
		return summary, err
	}
	for _, item := range alerts {
		summary.RecentAlerts = append(summary.RecentAlerts, dto.OpsReportAlert{
			Type:        item.Type,
			Status:      item.Status,
			AlertDetail: item.AlertDetail,
			CreatedAt:   item.CreatedAt,
		})
	}
	return summary, nil
}
