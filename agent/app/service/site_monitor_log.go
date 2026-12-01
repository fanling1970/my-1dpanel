package service

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/global"
	"gorm.io/gorm"
)

const (
	siteMonitorLogBatchSize = 500
	siteMonitorLogMaxLines  = 20000
)

var accessLogPattern = regexp.MustCompile(`^(\S+) \S+ \S+ \[([^\]]+)\] "(\S+) (\S+) [^"]*" (\d{3}) (\d+|-) "([^"]*)" "([^"]*)"(?: "([^"]*)")?`)

func (s *SiteMonitorService) LogSetting() (dto.SiteMonitorLogSetting, error) {
	setting, err := loadSiteMonitorLogSetting()
	if err != nil {
		return dto.SiteMonitorLogSetting{}, err
	}
	return dto.SiteMonitorLogSetting{
		Enabled:           setting.Enabled,
		RetentionDays:     setting.RetentionDays,
		ExcludeStatus:     setting.ExcludeStatus,
		ExcludeExtensions: setting.ExcludeExtensions,
		ExcludeURIs:       setting.ExcludeUris,
		ExcludeIPs:        setting.ExcludeIps,
		ExcludeUserAgents: setting.ExcludeUserAgents,
		CDN:               setting.CDN,
	}, nil
}

func (s *SiteMonitorService) UpdateLogSetting(req dto.SiteMonitorLogSetting) error {
	setting, err := loadSiteMonitorLogSetting()
	if err != nil {
		return err
	}
	return global.DB.Model(&model.SiteMonitorLogSetting{}).Where("id = ?", setting.ID).Updates(map[string]interface{}{
		"enabled":             req.Enabled,
		"retention_days":      req.RetentionDays,
		"exclude_status":      strings.TrimSpace(req.ExcludeStatus),
		"exclude_extensions":  strings.TrimSpace(req.ExcludeExtensions),
		"exclude_uris":        strings.TrimSpace(req.ExcludeURIs),
		"exclude_ips":         strings.TrimSpace(req.ExcludeIPs),
		"exclude_user_agents": strings.TrimSpace(req.ExcludeUserAgents),
		"cdn":                 req.CDN,
	}).Error
}

func loadSiteMonitorLogSetting() (model.SiteMonitorLogSetting, error) {
	var setting model.SiteMonitorLogSetting
	err := global.DB.First(&setting, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		setting = model.SiteMonitorLogSetting{ID: 1, Enabled: true, RetentionDays: 180}
		if createErr := global.DB.Create(&setting).Error; createErr != nil {
			return setting, createErr
		}
		return setting, nil
	}
	return setting, err
}

func (s *SiteMonitorService) CollectLogs() {
	setting, err := loadSiteMonitorLogSetting()
	if err != nil {
		return
	}
	if !setting.Enabled {
		return
	}
	var websites []model.Website
	if err := global.DB.Where("access_log = ?", true).Find(&websites).Error; err != nil {
		return
	}
	for _, website := range websites {
		s.collectWebsiteLog(website, setting)
	}
	cutoff := time.Now().AddDate(0, 0, -setting.RetentionDays)
	global.DB.Where("log_time < ?", cutoff).Delete(&model.SiteMonitorRequestLog{})
}

func (s *SiteMonitorService) collectWebsiteLog(website model.Website, setting model.SiteMonitorLogSetting) {
	logPath := filepath.Join("/www/sites", website.Alias, "log", "access.log")
	info, err := os.Stat(logPath)
	if err != nil || info.IsDir() {
		return
	}
	var offset model.SiteMonitorLogOffset
	if err := global.DB.Where("website_id = ?", website.ID).First(&offset).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return
		}
		offset = model.SiteMonitorLogOffset{WebsiteID: website.ID, LogPath: logPath}
		if createErr := global.DB.Create(&offset).Error; createErr != nil {
			return
		}
	}
	if offset.LogPath != logPath {
		offset.LogPath = logPath
		offset.Offset = 0
	}
	if info.Size() < offset.Offset {
		offset.Offset = 0
	}

	file, err := os.Open(logPath)
	if err != nil {
		return
	}
	defer file.Close()
	if _, err := file.Seek(offset.Offset, 0); err != nil {
		return
	}

	statusExcludes := splitCommaList(setting.ExcludeStatus)
	extensionExcludes := splitCommaList(setting.ExcludeExtensions)
	uriExcludes := splitCommaList(setting.ExcludeUris)
	ipExcludes := splitCommaList(setting.ExcludeIps)
	uaExcludes := splitCommaList(setting.ExcludeUserAgents)

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	consumed := offset.Offset
	lineCount := 0
	batch := make([]model.SiteMonitorRequestLog, 0, siteMonitorLogBatchSize)
	for scanner.Scan() {
		line := scanner.Text()
		consumed += int64(len(line)) + 1
		lineCount++
		if lineCount > siteMonitorLogMaxLines {
			break
		}
		entry, ok := parseAccessLogLine(line)
		if !ok {
			continue
		}
		if setting.CDN && entry.XForwardedFor != "" {
			if forwarded := strings.TrimSpace(strings.Split(entry.XForwardedFor, ",")[0]); forwarded != "" {
				entry.RemoteIP = forwarded
			}
		}
		if isExcludedAccessLog(entry, statusExcludes, extensionExcludes, uriExcludes, ipExcludes, uaExcludes) {
			continue
		}
		entry.WebsiteID = website.ID
		entry.WebsiteAlias = website.Alias
		batch = append(batch, entry)
		if len(batch) >= siteMonitorLogBatchSize {
			global.DB.CreateInBatches(batch, siteMonitorLogBatchSize)
			batch = batch[:0]
		}
	}
	if len(batch) > 0 {
		global.DB.CreateInBatches(batch, siteMonitorLogBatchSize)
	}
	if consumed > info.Size() {
		consumed = info.Size()
	}
	global.DB.Model(&model.SiteMonitorLogOffset{}).Where("id = ?", offset.ID).Updates(map[string]interface{}{
		"log_path":  logPath,
		"offset":    consumed,
		"file_size": info.Size(),
	})
}

func parseAccessLogLine(line string) (model.SiteMonitorRequestLog, bool) {
	matches := accessLogPattern.FindStringSubmatch(line)
	if len(matches) < 10 {
		return model.SiteMonitorRequestLog{}, false
	}
	logTime, err := time.Parse("02/Jan/2006:15:04:05 -0700", matches[2])
	if err != nil {
		return model.SiteMonitorRequestLog{}, false
	}
	status, _ := strconv.Atoi(matches[5])
	bytesValue, _ := strconv.ParseInt(matches[6], 10, 64)
	return model.SiteMonitorRequestLog{
		LogTime:       logTime,
		RemoteIP:      matches[1],
		Method:        matches[3],
		URI:           matches[4],
		Status:        status,
		Bytes:         bytesValue,
		Referer:       matches[7],
		UserAgent:     matches[8],
		XForwardedFor: matches[9],
	}, true
}

func isExcludedAccessLog(
	entry model.SiteMonitorRequestLog,
	statuses, extensions, uris, ips, userAgents []string,
) bool {
	for _, status := range statuses {
		if strconv.Itoa(entry.Status) == status {
			return true
		}
	}
	pathPart := entry.URI
	if idx := strings.Index(pathPart, "?"); idx >= 0 {
		pathPart = pathPart[:idx]
	}
	for _, extension := range extensions {
		if extension != "" && strings.HasSuffix(strings.ToLower(pathPart), strings.ToLower(extension)) {
			return true
		}
	}
	for _, uri := range uris {
		if uri != "" && strings.Contains(pathPart, uri) {
			return true
		}
	}
	for _, ip := range ips {
		if ip != "" && entry.RemoteIP == ip {
			return true
		}
	}
	for _, userAgent := range userAgents {
		if userAgent != "" && strings.Contains(strings.ToLower(entry.UserAgent), strings.ToLower(userAgent)) {
			return true
		}
	}
	return false
}

func splitCommaList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func (s *SiteMonitorService) LogOverview() (dto.SiteMonitorLogOverview, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	result := dto.SiteMonitorLogOverview{
		Trend:    make([]dto.SiteMonitorLogDay, 0, 7),
		TopSites: make([]dto.SiteMonitorLogSite, 0, 5),
	}
	if err := global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ?", todayStart).Count(&result.TodayRequests).Error; err != nil {
		return result, err
	}
	global.DB.Model(&model.SiteMonitorRequestLog{}).
		Where("log_time >= ? AND status >= 400 AND status < 500", todayStart).Count(&result.Today4xx)
	global.DB.Model(&model.SiteMonitorRequestLog{}).
		Where("log_time >= ? AND status >= 500", todayStart).Count(&result.Today5xx)
	var uniqueIPs int64
	global.DB.Model(&model.SiteMonitorRequestLog{}).
		Where("log_time >= ?", todayStart).
		Select("COUNT(DISTINCT remote_ip)").Scan(&uniqueIPs)
	result.TodayIPs = uniqueIPs

	start := todayStart.AddDate(0, 0, -6)
	for i := 0; i < 7; i++ {
		day := start.AddDate(0, 0, i)
		next := day.AddDate(0, 0, 1)
		var requests, status4xx, status5xx int64
		global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ? AND log_time < ?", day, next).Count(&requests)
		global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ? AND log_time < ? AND status >= 400 AND status < 500", day, next).Count(&status4xx)
		global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ? AND log_time < ? AND status >= 500", day, next).Count(&status5xx)
		result.Trend = append(result.Trend, dto.SiteMonitorLogDay{
			Date:      day.Format("2006-01-02"),
			Requests:  requests,
			Status4xx: status4xx,
			Status5xx: status5xx,
		})
	}

	global.DB.Model(&model.SiteMonitorRequestLog{}).
		Where("log_time >= ? AND website_alias <> ''", start).
		Select("website_alias as alias, COUNT(*) as requests").
		Group("website_alias").
		Order("requests DESC").
		Limit(5).
		Scan(&result.TopSites)
	return result, nil
}

func (s *SiteMonitorService) LogStats(req dto.SiteMonitorLogStatsReq) (dto.SiteMonitorLogStats, error) {
	days := req.Days
	if days <= 0 {
		days = 7
	}
	if days > 90 {
		days = 90
	}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
	result := dto.SiteMonitorLogStats{
		TopURIs:       make([]dto.SiteMonitorLogKV, 0, 10),
		TopStatus:     make([]dto.SiteMonitorLogStatus, 0, 10),
		TopIPs:        make([]dto.SiteMonitorLogKV, 0, 10),
		TopUserAgents: make([]dto.SiteMonitorLogKV, 0, 10),
		Trend:         make([]dto.SiteMonitorLogDay, 0, days),
	}
	buildQuery := func() *gorm.DB {
		query := global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ?", start)
		if req.WebsiteID > 0 {
			query = query.Where("website_id = ?", req.WebsiteID)
		}
		return query
	}

	var totals struct {
		Requests int64
		Bytes    int64
	}
	buildQuery().Select("COUNT(*) as requests, COALESCE(SUM(bytes),0) as bytes").Scan(&totals)
	result.Requests = totals.Requests
	result.Bytes = totals.Bytes
	buildQuery().Where("status >= 400 AND status < 500").Count(&result.Status4xx)
	buildQuery().Where("status >= 500").Count(&result.Status5xx)

	buildQuery().
		Select("uri as name, COUNT(*) as count").
		Group("uri").
		Order("count DESC").
		Limit(10).
		Scan(&result.TopURIs)
	buildQuery().
		Select("status, COUNT(*) as count").
		Group("status").
		Order("count DESC").
		Limit(10).
		Scan(&result.TopStatus)
	buildQuery().
		Select("remote_ip as name, COUNT(*) as count").
		Group("remote_ip").
		Order("count DESC").
		Limit(10).
		Scan(&result.TopIPs)
	buildQuery().
		Select("user_agent as name, COUNT(*) as count").
		Group("user_agent").
		Order("count DESC").
		Limit(10).
		Scan(&result.TopUserAgents)

	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i)
		next := day.AddDate(0, 0, 1)
		dayQuery := func() *gorm.DB {
			query := global.DB.Model(&model.SiteMonitorRequestLog{}).Where("log_time >= ? AND log_time < ?", day, next)
			if req.WebsiteID > 0 {
				query = query.Where("website_id = ?", req.WebsiteID)
			}
			return query
		}
		var requests, status4xx, status5xx int64
		dayQuery().Count(&requests)
		dayQuery().Where("status >= 400 AND status < 500").Count(&status4xx)
		dayQuery().Where("status >= 500").Count(&status5xx)
		result.Trend = append(result.Trend, dto.SiteMonitorLogDay{
			Date:      day.Format("2006-01-02"),
			Requests:  requests,
			Status4xx: status4xx,
			Status5xx: status5xx,
		})
	}
	return result, nil
}

func (s *SiteMonitorService) LogWebsites() ([]dto.SiteMonitorLogWebsite, error) {
	var websites []model.Website
	if err := global.DB.Where("access_log = ?", true).Order("id DESC").Find(&websites).Error; err != nil {
		return nil, err
	}
	items := make([]dto.SiteMonitorLogWebsite, 0, len(websites))
	for _, website := range websites {
		items = append(items, dto.SiteMonitorLogWebsite{
			ID:    website.ID,
			Alias: website.Alias,
			Name:  website.PrimaryDomain,
		})
	}
	return items, nil
}

func (s *SiteMonitorService) LogRequests(req dto.SiteMonitorLogRequestSearch) (int64, []dto.SiteMonitorLogDTO, error) {
	query := global.DB.Model(&model.SiteMonitorRequestLog{})
	if req.WebsiteID > 0 {
		query = query.Where("website_id = ?", req.WebsiteID)
	}
	if req.Status > 0 {
		query = query.Where("status = ?", req.Status)
	}
	if strings.TrimSpace(req.IP) != "" {
		query = query.Where("remote_ip LIKE ?", "%"+strings.TrimSpace(req.IP)+"%")
	}
	if strings.TrimSpace(req.URI) != "" {
		query = query.Where("uri LIKE ?", "%"+strings.TrimSpace(req.URI)+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var logs []model.SiteMonitorRequestLog
	if err := query.Order("log_time DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&logs).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.SiteMonitorLogDTO, 0, len(logs))
	for _, item := range logs {
		items = append(items, dto.SiteMonitorLogDTO{
			ID:           item.ID,
			WebsiteID:    item.WebsiteID,
			WebsiteAlias: item.WebsiteAlias,
			LogTime:      item.LogTime,
			RemoteIP:     item.RemoteIP,
			Method:       item.Method,
			URI:          item.URI,
			Status:       item.Status,
			Bytes:        item.Bytes,
			UserAgent:    item.UserAgent,
			Referer:      item.Referer,
		})
	}
	return total, items, nil
}
