package service

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/constant"
	"github.com/1Panel-dev/1Panel/agent/global"
	alertUtil "github.com/1Panel-dev/1Panel/agent/utils/alert"
	"github.com/1Panel-dev/1Panel/agent/utils/xpack"
	"gorm.io/gorm"
)

type ISiteMonitorService interface {
	Page(req dto.SiteMonitorSearch) (int64, []dto.SiteMonitorDTO, error)
	Create(req dto.SiteMonitorCreate) error
	Update(req dto.SiteMonitorUpdate) error
	Delete(id uint) error
	Check(id uint) (dto.SiteMonitorDTO, error)
	PageRecords(req dto.SiteMonitorRecordSearch) (int64, []dto.SiteMonitorRecordDTO, error)
	RunChecks()
	LogSetting() (dto.SiteMonitorLogSetting, error)
	UpdateLogSetting(req dto.SiteMonitorLogSetting) error
	CollectLogs()
	LogOverview() (dto.SiteMonitorLogOverview, error)
	LogStats(req dto.SiteMonitorLogStatsReq) (dto.SiteMonitorLogStats, error)
	LogRequests(req dto.SiteMonitorLogRequestSearch) (int64, []dto.SiteMonitorLogDTO, error)
	LogWebsites() ([]dto.SiteMonitorLogWebsite, error)
}

type SiteMonitorService struct{}

func NewISiteMonitorService() ISiteMonitorService {
	return &SiteMonitorService{}
}

func (s *SiteMonitorService) Page(req dto.SiteMonitorSearch) (int64, []dto.SiteMonitorDTO, error) {
	var total int64
	query := global.DB.Model(&model.SiteMonitor{})
	if strings.TrimSpace(req.Name) != "" {
		query = query.Where("name LIKE ?", "%"+strings.TrimSpace(req.Name)+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var monitors []model.SiteMonitor
	if err := query.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&monitors).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.SiteMonitorDTO, 0, len(monitors))
	for _, item := range monitors {
		items = append(items, loadSiteMonitorDTO(item))
	}
	return total, items, nil
}

func (s *SiteMonitorService) Create(req dto.SiteMonitorCreate) error {
	normalizedURL, err := normalizeSiteMonitorURL(req.URL)
	if err != nil {
		return err
	}
	monitor := model.SiteMonitor{
		Name:     strings.TrimSpace(req.Name),
		URL:      normalizedURL,
		Interval: req.Interval,
		Timeout:  req.Timeout,
		Enabled:  req.Enabled,
		Status:   "pending",
	}
	return global.DB.Create(&monitor).Error
}

func (s *SiteMonitorService) Update(req dto.SiteMonitorUpdate) error {
	normalizedURL, err := normalizeSiteMonitorURL(req.URL)
	if err != nil {
		return err
	}
	var monitor model.SiteMonitor
	if err := global.DB.First(&monitor, req.ID).Error; err != nil {
		return err
	}
	return global.DB.Model(&model.SiteMonitor{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
		"name":     strings.TrimSpace(req.Name),
		"url":      normalizedURL,
		"interval": req.Interval,
		"timeout":  req.Timeout,
		"enabled":  req.Enabled,
	}).Error
}

func (s *SiteMonitorService) Delete(id uint) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.SiteMonitor{}, id).Error; err != nil {
			return err
		}
		return tx.Where("monitor_id = ?", id).Delete(&model.SiteMonitorRecord{}).Error
	})
}

func (s *SiteMonitorService) Check(id uint) (dto.SiteMonitorDTO, error) {
	var monitor model.SiteMonitor
	if err := global.DB.First(&monitor, id).Error; err != nil {
		return dto.SiteMonitorDTO{}, err
	}
	s.checkOne(&monitor)
	return loadSiteMonitorDTO(monitor), nil
}

func (s *SiteMonitorService) PageRecords(req dto.SiteMonitorRecordSearch) (int64, []dto.SiteMonitorRecordDTO, error) {
	var total int64
	query := global.DB.Model(&model.SiteMonitorRecord{}).Where("monitor_id = ?", req.MonitorID)
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var records []model.SiteMonitorRecord
	if err := query.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&records).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.SiteMonitorRecordDTO, 0, len(records))
	for _, item := range records {
		items = append(items, dto.SiteMonitorRecordDTO{
			ID:         item.ID,
			MonitorID:  item.MonitorID,
			Success:    item.Success,
			StatusCode: item.StatusCode,
			Latency:    item.Latency,
			Message:    item.Message,
			CreatedAt:  item.CreatedAt,
		})
	}
	return total, items, nil
}

// RunChecks 由 cron 定时调用，只探测到达间隔时间的启用站点。
func (s *SiteMonitorService) RunChecks() {
	var monitors []model.SiteMonitor
	if err := global.DB.Where("enabled = ?", true).Find(&monitors).Error; err != nil {
		global.LOG.Errorf("load site monitors failed: %v", err)
		return
	}
	now := time.Now()
	for i := range monitors {
		item := &monitors[i]
		if item.LastCheckAt != nil && now.Sub(*item.LastCheckAt) < time.Duration(item.Interval)*time.Second {
			continue
		}
		s.checkOne(item)
	}
}

func (s *SiteMonitorService) checkOne(monitor *model.SiteMonitor) {
	start := time.Now()
	client := &http.Client{
		Timeout:   time.Duration(monitor.Timeout) * time.Second,
		Transport: xpack.MultiNodeProvider.LoadRequestTransport(),
	}
	resp, err := client.Get(monitor.URL)
	latency := time.Since(start).Milliseconds()

	success := false
	statusCode := 0
	message := ""
	if err != nil {
		message = err.Error()
	} else {
		statusCode = resp.StatusCode
		_ = resp.Body.Close()
		success = resp.StatusCode >= 200 && resp.StatusCode < 400
		if !success {
			message = fmt.Sprintf("HTTP status %d", resp.StatusCode)
		}
	}
	if len(message) > 500 {
		message = message[:500]
	}

	oldStatus := monitor.Status
	status := "healthy"
	if !success {
		status = "unhealthy"
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":        status,
		"status_code":   statusCode,
		"latency":       latency,
		"message":       message,
		"last_check_at": now,
		"total":         gorm.Expr("total + 1"),
	}
	if success {
		updates["success"] = gorm.Expr("success + 1")
	}
	if err := global.DB.Model(&model.SiteMonitor{}).Where("id = ?", monitor.ID).Updates(updates).Error; err != nil {
		global.LOG.Errorf("update site monitor %d failed: %v", monitor.ID, err)
		return
	}
	_ = global.DB.Create(&model.SiteMonitorRecord{
		MonitorID:  monitor.ID,
		Success:    success,
		StatusCode: statusCode,
		Latency:    latency,
		Message:    message,
	}).Error

	monitor.Status = status
	monitor.StatusCode = statusCode
	monitor.Latency = latency
	monitor.Message = message
	monitor.LastCheckAt = &now
	monitor.Total++
	if success {
		monitor.Success++
	}

	if oldStatus != "unhealthy" && !success {
		sendSiteMonitorAlert(*monitor, false)
	}
	if oldStatus == "unhealthy" && success {
		sendSiteMonitorAlert(*monitor, true)
	}
}

func sendSiteMonitorAlert(monitor model.SiteMonitor, recovered bool) {
	var configs []model.AlertConfig
	if err := global.AlertDB.Where("status = ?", constant.AlertEnable).Find(&configs).Error; err != nil {
		global.LOG.Errorf("load alert config for site monitor failed: %v", err)
		return
	}
	title := fmt.Sprintf("Site monitor %s is unreachable", monitor.Name)
	if recovered {
		title = fmt.Sprintf("Site monitor %s recovered", monitor.Name)
	}
	alert := dto.AlertDTO{
		Type:    "siteMonitor",
		Title:   title,
		Project: monitor.Name,
		Status:  constant.AlertEnable,
	}
	params := []dto.Param{
		{Index: "1", Key: "name", Value: monitor.Name},
		{Index: "2", Key: "url", Value: monitor.URL},
		{Index: "3", Key: "message", Value: monitor.Message},
	}
	transport := xpack.MultiNodeProvider.LoadRequestTransport()
	agentInfo, _ := xpack.MultiNodeProvider.GetAgentInfo()
	for _, config := range configs {
		if config.Type != constant.Email && config.Type != constant.Custom {
			continue
		}
		create := dto.AlertLogCreate{
			Type:        "siteMonitor",
			Count:       1,
			AlertId:     0,
			AlertRule:   title,
			AlertDetail: title,
			Method:      strconv.Itoa(int(config.ID)),
		}
		if config.Type == constant.Email {
			if err := alertUtil.CreateEmailAlertLog(create, alert, params, transport, agentInfo, config); err != nil {
				global.LOG.Errorf("send site monitor email failed: %v", err)
			}
			continue
		}
		if err := alertUtil.CreateCustomWebhookAlertLog("siteMonitor", alert, create, monitor.Name, params, config, transport, agentInfo); err != nil {
			global.LOG.Errorf("send site monitor webhook failed: %v", err)
		}
	}
}

func loadSiteMonitorDTO(item model.SiteMonitor) dto.SiteMonitorDTO {
	uptime := 0.0
	if item.Total > 0 {
		uptime = float64(item.Success) / float64(item.Total) * 100
	}
	return dto.SiteMonitorDTO{
		ID:          item.ID,
		Name:        item.Name,
		URL:         item.URL,
		Interval:    item.Interval,
		Timeout:     item.Timeout,
		Enabled:     item.Enabled,
		Status:      item.Status,
		StatusCode:  item.StatusCode,
		Latency:     item.Latency,
		Message:     item.Message,
		LastCheckAt: item.LastCheckAt,
		Total:       item.Total,
		Success:     item.Success,
		Uptime:      uptime,
		CreatedAt:   item.CreatedAt,
	}
}

func normalizeSiteMonitorURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errors.New("url is required")
	}
	if !strings.Contains(value, "://") {
		value = "http://" + value
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return "", errors.New("invalid url")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("url scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", errors.New("invalid url host")
	}
	return value, nil
}
