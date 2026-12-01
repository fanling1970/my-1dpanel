package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/dto"
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/global"
	"gorm.io/gorm"
)

const (
	tamperMaxFiles         = 20000
	tamperBackupLimitKey   = "TamperBackupLimitMB"
	tamperBackupLimitValue = "512"
)

type ITamperService interface {
	Page(req dto.TamperSearch) (int64, []dto.TamperDTO, error)
	Websites() ([]dto.TamperWebsiteOption, error)
	Create(req dto.TamperCreate) error
	Update(req dto.TamperUpdate) error
	Delete(id uint) error
	Scan(id uint) (dto.TamperDTO, error)
	PageRecords(req dto.TamperRecordSearch) (int64, []dto.TamperRecordDTO, error)
	PreviewRestore(id uint) (dto.TamperPreview, error)
	Restore(id uint) (dto.TamperRestoreResult, error)
	Usage() (dto.TamperUsage, error)
	UpdateLimit(limitMB int64) error
	RunChecks()
}

type TamperService struct{}

func NewITamperService() ITamperService {
	return &TamperService{}
}

func (s *TamperService) Page(req dto.TamperSearch) (int64, []dto.TamperDTO, error) {
	var total int64
	query := global.DB.Model(&model.TamperRule{})
	if strings.TrimSpace(req.Name) != "" {
		query = query.Where("name LIKE ?", "%"+strings.TrimSpace(req.Name)+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rules []model.TamperRule
	if err := query.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&rules).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.TamperDTO, 0, len(rules))
	for _, item := range rules {
		items = append(items, loadTamperDTO(item))
	}
	return total, items, nil
}

func (s *TamperService) Create(req dto.TamperCreate) error {
	targetPath, ruleType, alias, websiteID, err := resolveTamperPath(req.Type, req.WebsiteID, req.Path)
	if err != nil {
		return err
	}
	return global.DB.Create(&model.TamperRule{
		Name:         strings.TrimSpace(req.Name),
		Path:         targetPath,
		Type:         ruleType,
		WebsiteID:    websiteID,
		WebsiteAlias: alias,
		Enabled:      req.Enabled,
		Status:       "pending",
	}).Error
}

func (s *TamperService) Update(req dto.TamperUpdate) error {
	targetPath, ruleType, alias, websiteID, err := resolveTamperPath(req.Type, req.WebsiteID, req.Path)
	if err != nil {
		return err
	}
	var rule model.TamperRule
	if err := global.DB.First(&rule, req.ID).Error; err != nil {
		return err
	}
	updates := map[string]interface{}{
		"name":          strings.TrimSpace(req.Name),
		"enabled":       req.Enabled,
		"type":          ruleType,
		"website_id":    websiteID,
		"website_alias": alias,
	}
	if filepath.Clean(targetPath) != rule.Path || ruleType != rule.Type || websiteID != rule.WebsiteID {
		updates["path"] = targetPath
		updates["baseline"] = ""
		updates["status"] = "pending"
		updates["file_count"] = 0
		updates["backup_size"] = 0
		updates["backed_up"] = 0
		updates["unbacked"] = 0
		_ = os.RemoveAll(tamperBackupDir(rule.ID))
	}
	return global.DB.Model(&model.TamperRule{}).Where("id = ?", req.ID).Updates(updates).Error
}

func (s *TamperService) Websites() ([]dto.TamperWebsiteOption, error) {
	var list []model.Website
	if err := global.DB.Order("id DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	options := make([]dto.TamperWebsiteOption, 0, len(list))
	for _, item := range list {
		sitePath := GetSitePath(item, SiteIndexDir)
		if item.SiteDir != "" && item.SiteDir != "/" {
			sitePath = path.Join(sitePath, item.SiteDir)
		}
		options = append(options, dto.TamperWebsiteOption{
			ID:    item.ID,
			Name:  item.PrimaryDomain,
			Alias: item.Alias,
			Path:  sitePath,
		})
	}
	return options, nil
}

func resolveTamperPath(ruleType string, websiteID uint, rawPath string) (string, string, string, uint, error) {
	if ruleType == "" {
		ruleType = "directory"
	}
	if ruleType == "website" {
		if websiteID == 0 {
			return "", "", "", 0, errors.New("website is required")
		}
		var website model.Website
		if err := global.DB.First(&website, websiteID).Error; err != nil {
			return "", "", "", 0, errors.New("website not found")
		}
		sitePath := GetSitePath(website, SiteIndexDir)
		if website.SiteDir != "" && website.SiteDir != "/" {
			sitePath = path.Join(sitePath, website.SiteDir)
		}
		info, err := os.Stat(sitePath)
		if err != nil || !info.IsDir() {
			return "", "", "", 0, errors.New("website directory is not accessible")
		}
		return sitePath, "website", website.Alias, website.ID, nil
	}
	targetPath, err := normalizeTamperPath(rawPath)
	if err != nil {
		return "", "", "", 0, err
	}
	return targetPath, "directory", "", 0, nil
}

func (s *TamperService) Delete(id uint) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.TamperRule{}, id).Error; err != nil {
			return err
		}
		if err := tx.Where("rule_id = ?", id).Delete(&model.TamperRecord{}).Error; err != nil {
			return err
		}
		return os.RemoveAll(tamperBackupDir(id))
	})
}

func (s *TamperService) Scan(id uint) (dto.TamperDTO, error) {
	var rule model.TamperRule
	if err := global.DB.First(&rule, id).Error; err != nil {
		return dto.TamperDTO{}, err
	}
	changes, err := s.scanRule(&rule)
	if err != nil {
		return dto.TamperDTO{}, err
	}
	for _, item := range changes {
		_ = global.DB.Create(&model.TamperRecord{
			RuleID: rule.ID,
			Path:   item.Path,
			Action: item.Action,
		}).Error
	}
	return loadTamperDTO(rule), nil
}

func (s *TamperService) PageRecords(req dto.TamperRecordSearch) (int64, []dto.TamperRecordDTO, error) {
	var total int64
	query := global.DB.Model(&model.TamperRecord{}).Where("rule_id = ?", req.RuleID)
	if err := query.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var records []model.TamperRecord
	if err := query.Order("id DESC").Offset((req.Page - 1) * req.PageSize).Limit(req.PageSize).Find(&records).Error; err != nil {
		return 0, nil, err
	}
	items := make([]dto.TamperRecordDTO, 0, len(records))
	for _, item := range records {
		items = append(items, dto.TamperRecordDTO{
			ID:        item.ID,
			RuleID:    item.RuleID,
			Path:      item.Path,
			Action:    item.Action,
			CreatedAt: item.CreatedAt,
		})
	}
	return total, items, nil
}

func (s *TamperService) PreviewRestore(id uint) (dto.TamperPreview, error) {
	var rule model.TamperRule
	if err := global.DB.First(&rule, id).Error; err != nil {
		return dto.TamperPreview{}, err
	}
	current, err := snapshotTamperFiles(rule.Path)
	if err != nil {
		return dto.TamperPreview{}, err
	}
	changes := diffTamperFiles(rule.Baseline, current)
	preview := dto.TamperPreview{Changes: make([]dto.TamperChange, 0, len(changes))}
	for _, item := range changes {
		preview.Changes = append(preview.Changes, dto.TamperChange{Path: item.Path, Action: item.Action})
		if item.Action == "added" {
			preview.Deletable++
			continue
		}
		if fileExists(filepath.Join(tamperBackupDir(rule.ID), item.Path)) {
			preview.Restorable++
		} else {
			preview.Unavailable++
		}
	}
	return preview, nil
}

func (s *TamperService) Restore(id uint) (dto.TamperRestoreResult, error) {
	var rule model.TamperRule
	if err := global.DB.First(&rule, id).Error; err != nil {
		return dto.TamperRestoreResult{}, err
	}
	current, err := snapshotTamperFiles(rule.Path)
	if err != nil {
		return dto.TamperRestoreResult{}, err
	}
	changes := diffTamperFiles(rule.Baseline, current)
	result := dto.TamperRestoreResult{}
	for _, item := range changes {
		targetPath := filepath.Join(rule.Path, filepath.FromSlash(item.Path))
		recordAction := "restored"
		switch item.Action {
		case "added":
			if err := os.Remove(targetPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				result.Failed++
				recordAction = "restore_failed"
			} else {
				result.Deleted++
			}
		case "modified", "deleted":
			sourcePath := filepath.Join(tamperBackupDir(rule.ID), item.Path)
			if !fileExists(sourcePath) {
				result.Unavailable++
				recordAction = "restore_unavailable"
				break
			}
			if err := copyTamperFile(sourcePath, targetPath); err != nil {
				result.Failed++
				recordAction = "restore_failed"
			} else {
				result.Restored++
			}
		default:
			continue
		}
		_ = global.DB.Create(&model.TamperRecord{
			RuleID: rule.ID,
			Path:   item.Path,
			Action: recordAction,
		}).Error
	}

	finalSnapshot, err := snapshotTamperFiles(rule.Path)
	if err == nil {
		rule.FileCount = len(finalSnapshot)
	}
	rule.Status = "healthy"
	now := time.Now()
	rule.LastCheckAt = &now
	_ = global.DB.Model(&model.TamperRule{}).Where("id = ?", rule.ID).Updates(map[string]interface{}{
		"status":        rule.Status,
		"file_count":    rule.FileCount,
		"last_check_at": now,
	}).Error
	return result, nil
}

func (s *TamperService) Usage() (dto.TamperUsage, error) {
	limitMB := s.limitMB()
	return dto.TamperUsage{UsedBytes: tamperBackupUsage(), LimitMB: limitMB}, nil
}

func (s *TamperService) UpdateLimit(limitMB int64) error {
	value := strconv.FormatInt(limitMB, 10)
	var setting model.Setting
	err := global.DB.Where("key = ?", tamperBackupLimitKey).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return global.DB.Create(&model.Setting{Key: tamperBackupLimitKey, Value: value}).Error
	}
	if err != nil {
		return err
	}
	return global.DB.Model(&model.Setting{}).Where("key = ?", tamperBackupLimitKey).Update("value", value).Error
}

func (s *TamperService) RunChecks() {
	var rules []model.TamperRule
	if err := global.DB.Where("enabled = ?", true).Find(&rules).Error; err != nil {
		global.LOG.Errorf("load tamper rules failed: %v", err)
		return
	}
	for i := range rules {
		rule := &rules[i]
		if rule.LastCheckAt != nil && time.Since(*rule.LastCheckAt) < 10*time.Minute {
			continue
		}
		changes, err := s.scanRule(rule)
		if err != nil {
			global.LOG.Errorf("scan tamper rule %d failed: %v", rule.ID, err)
			continue
		}
		for _, item := range changes {
			_ = global.DB.Create(&model.TamperRecord{
				RuleID: rule.ID,
				Path:   item.Path,
				Action: item.Action,
			}).Error
		}
	}
}

func (s *TamperService) scanRule(rule *model.TamperRule) ([]dto.TamperChange, error) {
	current, err := snapshotTamperFiles(rule.Path)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	status := "healthy"
	changes := make([]dto.TamperChange, 0)

	if strings.TrimSpace(rule.Baseline) == "" {
		baseline, _ := json.Marshal(current)
		rule.Baseline = string(baseline)
		backedUp, unbacked, backupSize := backupTamperFiles(rule, current)
		rule.BackedUp = backedUp
		rule.Unbacked = unbacked
		rule.BackupSize = backupSize
	} else {
		changes = diffTamperFiles(rule.Baseline, current)
		if len(changes) > 0 {
			status = "changed"
		}
	}

	rule.FileCount = len(current)
	changesCount := len(changes)
	today := now.Format("2006-01-02")
	if rule.ProtectDate != today {
		rule.TodayProtect = 0
		rule.ProtectDate = today
	}
	if changesCount > 0 {
		rule.TotalProtect += changesCount
		rule.TodayProtect += changesCount
	}
	if err := global.DB.Model(&model.TamperRule{}).Where("id = ?", rule.ID).Updates(map[string]interface{}{
		"baseline":      rule.Baseline,
		"file_count":    rule.FileCount,
		"status":        status,
		"last_check_at": now,
		"backup_size":   rule.BackupSize,
		"backed_up":     rule.BackedUp,
		"unbacked":      rule.Unbacked,
		"total_protect": rule.TotalProtect,
		"today_protect": rule.TodayProtect,
		"protect_date":  rule.ProtectDate,
	}).Error; err != nil {
		return nil, err
	}
	rule.Status = status
	rule.LastCheckAt = &now
	return changes, nil
}

func diffTamperFiles(baselineJSON string, current map[string]string) []dto.TamperChange {
	var baseline map[string]string
	if err := json.Unmarshal([]byte(baselineJSON), &baseline); err != nil {
		baseline = map[string]string{}
	}
	changes := make([]dto.TamperChange, 0)
	for path, hash := range current {
		oldHash, exists := baseline[path]
		if !exists {
			changes = append(changes, dto.TamperChange{Path: path, Action: "added"})
			continue
		}
		if oldHash != hash {
			changes = append(changes, dto.TamperChange{Path: path, Action: "modified"})
		}
	}
	for path := range baseline {
		if _, exists := current[path]; !exists {
			changes = append(changes, dto.TamperChange{Path: path, Action: "deleted"})
		}
	}
	return changes
}

func snapshotTamperFiles(root string) (map[string]string, error) {
	files := make(map[string]string)
	count := 0
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}
		count++
		if count > tamperMaxFiles {
			return errTamperTooManyFiles
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		hash, err := fileSHA256(path)
		if err != nil {
			return nil
		}
		files[filepath.ToSlash(rel)] = hash
		return nil
	})
	if errors.Is(walkErr, errTamperTooManyFiles) {
		return files, nil
	}
	return files, walkErr
}

func backupTamperFiles(rule *model.TamperRule, current map[string]string) (int, int, int64) {
	dir := tamperBackupDir(rule.ID)
	_ = os.RemoveAll(dir)
	budget := sLimitBytes() - tamperBackupUsage() + dirSize(dir)
	backedUp, unbacked := 0, 0
	var used int64
	for rel := range current {
		sourcePath := filepath.Join(rule.Path, filepath.FromSlash(rel))
		info, err := os.Stat(sourcePath)
		if err != nil {
			unbacked++
			continue
		}
		if used+info.Size() > budget {
			unbacked++
			continue
		}
		targetPath := filepath.Join(dir, filepath.FromSlash(rel))
		if err := copyTamperFile(sourcePath, targetPath); err != nil {
			unbacked++
			continue
		}
		used += info.Size()
		backedUp++
	}
	return backedUp, unbacked, used
}

func copyTamperFile(source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func tamperBackupDir(ruleID uint) string {
	return filepath.Join(global.Dir.DataDir, "tamper", strconv.FormatUint(uint64(ruleID), 10))
}

func tamperBackupUsage() int64 {
	return dirSize(filepath.Join(global.Dir.DataDir, "tamper"))
}

func dirSize(root string) int64 {
	var size int64
	_ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}

func sLimitBytes() int64 {
	var setting model.Setting
	if err := global.DB.Where("key = ?", tamperBackupLimitKey).First(&setting).Error; err != nil {
		return 512 * 1024 * 1024
	}
	mb, err := strconv.ParseInt(strings.TrimSpace(setting.Value), 10, 64)
	if err != nil || mb <= 0 {
		return 512 * 1024 * 1024
	}
	return mb * 1024 * 1024
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (s *TamperService) limitMB() int64 {
	return sLimitBytes() / 1024 / 1024
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func loadTamperDTO(rule model.TamperRule) dto.TamperDTO {
	ruleType := rule.Type
	if ruleType == "" {
		ruleType = "directory"
	}
	return dto.TamperDTO{
		ID:           rule.ID,
		Name:         rule.Name,
		Path:         rule.Path,
		Type:         ruleType,
		WebsiteID:    rule.WebsiteID,
		WebsiteAlias: rule.WebsiteAlias,
		Enabled:      rule.Enabled,
		Status:       rule.Status,
		FileCount:    rule.FileCount,
		TotalProtect: rule.TotalProtect,
		TodayProtect: rule.TodayProtect,
		BackupSize:   rule.BackupSize,
		BackedUp:     rule.BackedUp,
		Unbacked:     rule.Unbacked,
		LastCheckAt:  rule.LastCheckAt,
		CreatedAt:    rule.CreatedAt,
	}
}

func normalizeTamperPath(raw string) (string, error) {
	value := filepath.Clean(strings.TrimSpace(raw))
	if value == "" || value == "." {
		return "", errors.New("path is required")
	}
	info, err := os.Stat(value)
	if err != nil {
		return "", errors.New("path is not accessible")
	}
	if !info.IsDir() {
		return "", errors.New("path must be a directory")
	}
	return value, nil
}

var errTamperTooManyFiles = errors.New("too many files")
