package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/1Panel-dev/1Panel/agent/app/task"
	"github.com/1Panel-dev/1Panel/agent/global"
	"github.com/1Panel-dev/1Panel/agent/i18n"
	"github.com/1Panel-dev/1Panel/agent/utils/docker"
	"github.com/1Panel-dev/1Panel/agent/utils/dockerhub"
	"github.com/1Panel-dev/1Panel/agent/utils/req_helper"
	"github.com/docker/cli/cli/config"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/docker/errdefs"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const imageCheckUpdateSetting = "ContainerImageUpdateEnabled"

type ImageCheckUpdateStatus struct {
	TaskID     string `json:"taskID"`
	Enabled    bool   `json:"enabled"`
	Running    bool   `json:"running"`
	Checked    int    `json:"checked"`
	Updates    int    `json:"updates"`
	Failed     int    `json:"failed"`
	Skipped    int    `json:"skipped"`
	Error      string `json:"error"`
	FinishedAt int64  `json:"finishedAt"`
}

var imageCheckUpdateState struct {
	sync.Mutex
	status ImageCheckUpdateStatus
}

func GetContainerImageCheckUpdateStatus() (ImageCheckUpdateStatus, error) {
	var setting model.Setting
	if err := global.DB.Where("key = ?", imageCheckUpdateSetting).First(&setting).Error; err != nil {
		return ImageCheckUpdateStatus{}, err
	}
	imageCheckUpdateState.Lock()
	defer imageCheckUpdateState.Unlock()
	status := imageCheckUpdateState.status
	status.Enabled = setting.Value == "Enable"
	return status, nil
}
func SetContainerImageCheckUpdateSchedule(enabled bool) error {
	value := "Disable"
	if enabled {
		value = "Enable"
	}
	return global.DB.Model(&model.Setting{}).Where("key = ?", imageCheckUpdateSetting).Update("value", value).Error
}

// StartContainerImageCheckUpdate coalesces manual and scheduled runs on this node.
func StartContainerImageCheckUpdate() (string, error) {
	imageCheckUpdateState.Lock()
	defer imageCheckUpdateState.Unlock()
	if imageCheckUpdateState.status.Running {
		return imageCheckUpdateState.status.TaskID, nil
	}
	taskItem, err := task.NewTask(i18n.GetMsgByKey("ContainerImageCheckUpdate"), task.TaskScan, task.TaskScopeImage, "", 0)
	if err != nil {
		return "", err
	}
	// Persist before returning the ID so the log drawer can immediately find it.
	if err := global.TaskDB.Save(taskItem.Task).Error; err != nil {
		_ = taskItem.Logger.Out.(io.Closer).Close()
		taskItem.DeleteLogFile()
		if cancel, ok := global.LoadTaskCancel(taskItem.TaskID); ok {
			cancel()
		}
		global.RemoveTaskCancel(taskItem.TaskID)
		return "", err
	}
	imageCheckUpdateState.status = ImageCheckUpdateStatus{Running: true, TaskID: taskItem.TaskID}
	go func() {
		result := ImageCheckUpdateStatus{TaskID: taskItem.TaskID}
		defer func() {
			result.FinishedAt = time.Now().UnixMilli()
			imageCheckUpdateState.Lock()
			imageCheckUpdateState.status = result
			imageCheckUpdateState.Unlock()
		}()
		// The action owns its deadline so the task runner waits for cleanup and logs.
		taskItem.AddSubTaskWithOps(i18n.GetMsgByKey("ContainerImageCheckUpdate"), func(t *task.Task) (err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					err = fmt.Errorf("image update check failed: %v", recovered)
				}
				t.Log(i18n.GetMsgWithMap("ContainerImageCheckSummary", map[string]interface{}{
					"checked": result.Checked, "updates": result.Updates, "failed": result.Failed, "skipped": result.Skipped,
				}))
			}()
			ctx, cancel := context.WithTimeout(t.TaskCtx, 30*time.Minute)
			defer cancel()
			if err = runContainerImageCheckUpdate(ctx, &result, t.Log); err != nil {
				return err
			}
			if result.Failed > 0 {
				return fmt.Errorf("%s", i18n.GetMsgWithMap("ContainerImageCheckFailures", map[string]interface{}{"count": result.Failed}))
			}
			return nil
		}, nil, 0, 0)
		if err := taskItem.Execute(); err != nil {
			result.Error = err.Error()
			global.LOG.Errorf("container image check: %s", err)
		}
	}()
	return taskItem.TaskID, nil
}

// These caches live only for one check. Remote results do not depend on a
// container's local image ID, which is compared separately for every baseline.
type imageCheckUpdateRepository struct {
	client     imageCheckUpdateHubClient
	err        error
	tags       []string
	tagsLoaded bool
	tagsErr    error
}
type imageCheckUpdateTargetKey struct {
	host, repository, tag string
	platform              dockerhub.Platform
}
type imageCheckUpdateTargetResult struct {
	target     dockerhub.Target
	compatible bool
	err        error
}
type imageCheckUpdateResult struct {
	record model.ContainerImageCheckUpdate
	err    error
}
type imageCheckUpdateCache struct {
	httpClient   *http.Client
	repositories map[string]*imageCheckUpdateRepository
	targets      map[imageCheckUpdateTargetKey]imageCheckUpdateTargetResult
	credentials  map[string][2]string
}

func (c *imageCheckUpdateCache) credential(host string) (string, string) {
	if cached, ok := c.credentials[host]; ok {
		return cached[0], cached[1]
	}
	username, password := loadImageCheckUpdateCredentials(host)
	c.credentials[host] = [2]string{username, password}
	return username, password
}

func runContainerImageCheckUpdate(ctx context.Context, result *ImageCheckUpdateStatus, logger func(string)) error {
	httpClient, err := newImageCheckUpdateHTTPClient()
	if err != nil {
		return err
	}
	if httpClient.Transport != nil {
		defer httpClient.CloseIdleConnections()
	}
	log := func(key string, values map[string]interface{}) {
		if logger != nil {
			logger(i18n.GetMsgWithMap(key, values))
		}
	}
	cli, err := newImageCheckUpdateDockerClient()
	if err != nil {
		return err
	}
	defer cli.Close()
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return err
	}
	log("ContainerImageCheckScope", map[string]interface{}{"count": len(containers)})
	// Load old results once, rather than issuing one SELECT for every failed check.
	var previousRows []model.ContainerImageCheckUpdate
	if err := global.DB.WithContext(ctx).Find(&previousRows).Error; err != nil {
		return err
	}
	previous := make(map[string]model.ContainerImageCheckUpdate, len(previousRows))
	for _, row := range previousRows {
		previous[row.ContainerID] = row
	}
	cache := imageCheckUpdateCache{httpClient: httpClient, repositories: map[string]*imageCheckUpdateRepository{}, targets: map[imageCheckUpdateTargetKey]imageCheckUpdateTargetResult{}, credentials: map[string][2]string{}}
	checks := map[string]imageCheckUpdateResult{}
	ids := make([]string, 0, len(containers))
	names := make(map[string]string, len(containers))
	pending := make([]model.ContainerImageCheckUpdate, 0, 100)
	for _, item := range containers {
		if err := ctx.Err(); err != nil {
			return err
		}
		ids = append(ids, item.ID)
		name := item.ID
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		names[item.ID] = name
		log("ContainerImageCheckItem", map[string]interface{}{"name": name, "image": item.Image})
		ref, supported := dockerhub.ParseReference(item.Image)
		key := ref.String() + "@" + item.ImageID
		entry, found := checks[key]
		if !found {
			entry.record, entry.err = checkContainerImageUpdate(ctx, cli, item, ref, supported, &cache)
			checks[key] = entry
		}
		record := entry.record
		record.ContainerID, record.ImageName = item.ID, item.Image
		if entry.err != nil {
			record.CheckStatus, record.CheckError = "failed", entry.err.Error()
			old := previous[item.ID]
			if old.ImageID == item.ImageID && old.ImageName == item.Image {
				record.LatestVersion, record.TargetImage, record.TargetImageID, record.HasUpdate = old.LatestVersion, old.TargetImage, old.TargetImageID, old.HasUpdate
			}
		}
		pending = append(pending, record)
		if len(pending) == 100 {
			if err := saveContainerImageCheckUpdates(ctx, cli, pending, names, result, log); err != nil {
				return err
			}
			pending = pending[:0]
		}
	}
	if err := saveContainerImageCheckUpdates(ctx, cli, pending, names, result, log); err != nil {
		return err
	}
	query := global.DB.WithContext(ctx).Where("1 = 1")
	if len(ids) > 0 {
		query = query.Where("container_id NOT IN ?", ids)
	}
	return query.Delete(&model.ContainerImageCheckUpdate{}).Error
}

func checkContainerImageUpdate(ctx context.Context, cli imageCheckUpdateDockerClient, item container.Summary, ref dockerhub.Ref, supported bool, cache *imageCheckUpdateCache) (model.ContainerImageCheckUpdate, error) {
	record := model.ContainerImageCheckUpdate{ImageID: item.ImageID, ImageName: item.Image, CheckStatus: "success", CheckedAt: time.Now()}
	if !supported {
		record.CheckStatus = "skipped"
		return record, nil
	}
	repository := ref.Host + "/" + ref.Repository
	inspected, err := cli.ImageInspect(ctx, item.ImageID)
	if err != nil {
		return record, err
	}
	cacheKey := ref.Host + "/" + ref.Repository
	repo, loaded := cache.repositories[cacheKey]
	if !loaded {
		repo = &imageCheckUpdateRepository{}
		username, password := cache.credential(ref.Host)
		repo.client, repo.err = newImageCheckUpdateHubClient(ctx, ref, username, password, cache.httpClient)
		cache.repositories[cacheKey] = repo
	}
	if repo.err != nil {
		return record, wrapImageCheckError(repository, ref.Tag+ref.Digest, repo.err)
	}
	// Digest-pinned images are immutable: verify the manifest exists instead of resolving a tag.
	if ref.Digest != "" {
		exists, existsErr := repo.client.Exists(ctx, ref.Digest)
		if existsErr != nil {
			return record, wrapImageCheckError(repository, ref.Digest, existsErr)
		}
		if !exists {
			return record, errors.New(i18n.GetMsgWithMap("ContainerImageDigestNotFound", map[string]interface{}{
				"repository": repository, "digest": ref.Digest,
			}))
		}
		record.LatestVersion = ref.Digest
		record.TargetImage = ref.String()
		record.TargetImageID = ref.Digest
		record.HasUpdate = false
		return record, nil
	}
	if dockerhub.NeedsTags(ref.Tag) {
		if !repo.tagsLoaded {
			repo.tags, repo.tagsErr = repo.client.Tags(ctx)
			repo.tagsLoaded = true
		}
		if repo.tagsErr != nil {
			return record, wrapImageCheckError(repository, ref.Tag, repo.tagsErr)
		}
	}
	platform := dockerhub.Platform{OS: inspected.Os, Architecture: inspected.Architecture, Variant: inspected.Variant}
	for _, candidate := range dockerhub.Candidates(ref.Tag, repo.tags) {
		key := imageCheckUpdateTargetKey{host: ref.Host, repository: ref.Repository, tag: candidate, platform: platform}
		remote, loaded := cache.targets[key]
		if !loaded {
			remote.target, remote.compatible, remote.err = repo.client.Resolve(ctx, candidate, platform)
			cache.targets[key] = remote
		}
		if remote.err != nil {
			return record, wrapImageCheckError(repository, candidate, remote.err)
		}
		if !remote.compatible {
			continue
		}
		record.LatestVersion = remote.target.Tag
		record.TargetImage = ref.Tagged(remote.target.Tag)
		record.TargetImageID = remote.target.ConfigDigest
		sameImage := inspected.ID == remote.target.ConfigDigest
		if inspected.Descriptor != nil {
			// The containerd store uses the pulled index/manifest as its image ID,
			// not the config digest. Persist the ID that pulling this tag will produce
			// so post-upgrade reconciliation uses the same identity as Docker.
			if remote.target.ReferenceDigest == "" {
				return record, errors.New(i18n.GetMsgWithMap("ContainerImageManifestDigestMissing", map[string]interface{}{
					"repository": repository,
				}))
			}
			record.TargetImageID = remote.target.ReferenceDigest
			sameImage = inspected.ID == remote.target.ReferenceDigest || inspected.ID == remote.target.Digest
		}
		// Both versioned and floating tags can be republished with new image content.
		record.HasUpdate = remote.target.Tag != ref.Tag || !sameImage
		return record, nil
	}
	return record, errors.New(i18n.GetMsgWithMap("ContainerImageNoCompatiblePlatform", map[string]interface{}{
		"repository": repository, "tag": ref.Tag, "os": platform.OS, "architecture": platform.Architecture,
	}))
}

// Revalidate immediately before each small write batch. Never hold a database
// transaction open while waiting for Docker or Docker Hub.
func saveContainerImageCheckUpdates(ctx context.Context, cli imageCheckUpdateDockerClient, pending []model.ContainerImageCheckUpdate, names map[string]string, result *ImageCheckUpdateStatus, log func(string, map[string]interface{})) error {
	records := make([]model.ContainerImageCheckUpdate, 0, len(pending))
	for _, record := range pending {
		current, err := cli.ContainerInspect(ctx, record.ContainerID)
		if err != nil && !errdefs.IsNotFound(err) {
			return err
		}
		if err != nil || current.Image != record.ImageID {
			result.Skipped++
			log("ContainerImageCheckChanged", map[string]interface{}{"name": names[record.ContainerID]})
			continue
		}
		records = append(records, record)
	}
	if len(records) == 0 {
		return nil
	}
	if err := global.DB.WithContext(ctx).Clauses(clause.OnConflict{UpdateAll: true}).CreateInBatches(&records, 100).Error; err != nil {
		return err
	}
	// Count and announce only results that were successfully persisted.
	for _, record := range records {
		values := map[string]interface{}{"name": names[record.ContainerID], "image": record.ImageName}
		switch record.CheckStatus {
		case "failed":
			result.Failed++
			values["error"] = record.CheckError
			log("ContainerImageCheckFailed", values)
		case "skipped":
			result.Skipped++
			log("ContainerImageCheckSkipped", values)
		default:
			result.Checked++
			if record.HasUpdate {
				result.Updates++
				values["target"] = record.TargetImage
				log("ContainerImageCheckAvailable", values)
			} else {
				log("ContainerImageCheckCurrent", values)
			}
		}
	}
	return nil
}

// sameContainerImage guards cached results after external image changes.
func sameContainerImage(stored, displayed string) bool {
	return strings.TrimPrefix(stored, "sha256:") == strings.TrimPrefix(displayed, "sha256:")
}

// Reconcile only after Docker confirms the replacement container uses the target.
func reconcileContainerImageCheckUpdate(oldID, newID, imageID, imageName string) error {
	return global.DB.Transaction(func(tx *gorm.DB) error {
		var previous model.ContainerImageCheckUpdate
		if err := tx.Where("container_id = ?", oldID).Find(&previous).Error; err != nil {
			return err
		}
		if previous.ContainerID == "" {
			return nil
		}
		if err := tx.Where("container_id = ?", oldID).Delete(&model.ContainerImageCheckUpdate{}).Error; err != nil {
			return err
		}
		if previous.TargetImageID != imageID {
			return nil
		}
		previous.ContainerID = newID
		previous.ImageID = imageID
		previous.ImageName = imageName
		previous.HasUpdate = false
		previous.CheckStatus = "success"
		previous.CheckError = ""
		previous.CheckedAt = time.Now()
		return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&previous).Error
	})
}

type imageCheckUpdateDockerClient interface {
	ContainerList(context.Context, container.ListOptions) ([]container.Summary, error)
	ContainerInspect(context.Context, string) (container.InspectResponse, error)
	ImageInspect(context.Context, string, ...client.ImageInspectOption) (image.InspectResponse, error)
	Close() error
}
type imageCheckUpdateHubClient interface {
	Tags(context.Context) ([]string, error)
	Resolve(context.Context, string, dockerhub.Platform) (dockerhub.Target, bool, error)
	Exists(context.Context, string) (bool, error)
}

var newImageCheckUpdateDockerClient = func() (imageCheckUpdateDockerClient, error) { return docker.NewDockerClient() }
var newImageCheckUpdateHubClient = func(ctx context.Context, ref dockerhub.Ref, username, password string, httpClient *http.Client) (imageCheckUpdateHubClient, error) {
	return dockerhub.New(ctx, ref, username, password, httpClient)
}

// newImageCheckUpdateHTTPClient keeps the configured proxy when present and otherwise
// talks to the registry directly, so a missing proxy no longer blocks update checks.
func newImageCheckUpdateHTTPClient() (*http.Client, error) {
	httpClient, err := req_helper.NewRuntimeHTTPClient()
	if errors.Is(err, req_helper.ErrProxyRequired) {
		return &http.Client{Timeout: 30 * time.Second}, nil
	}
	return httpClient, err
}

func loadImageCheckUpdateCredentials(host string) (string, string) {
	cfg := config.LoadDefaultConfigFile(io.Discard)
	if cfg == nil {
		return "", ""
	}
	candidates := []string{host, "https://" + host, "http://" + host}
	if host == "docker.io" {
		candidates = []string{"https://index.docker.io/v1/", "docker.io", "registry-1.docker.io"}
	}
	for _, item := range candidates {
		auth, err := cfg.GetAuthConfig(item)
		if err == nil && auth.Username != "" {
			return auth.Username, auth.Password
		}
	}
	return "", ""
}

// wrapImageCheckError turns registry/network failures into actionable messages
// instead of asking users to configure a proxy first.
func wrapImageCheckError(repository, tag string, err error) error {
	message := err.Error()
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "requires authentication") || strings.Contains(message, "HTTP 401") || strings.Contains(message, "HTTP 403"):
		return errors.New(i18n.GetMsgWithMap("ContainerImageRegistryAuthRequired", map[string]interface{}{
			"repository": repository,
		}))
	case strings.Contains(message, "HTTP 404") || strings.Contains(lower, "manifest unknown") || strings.Contains(lower, "not found"):
		return errors.New(i18n.GetMsgWithMap("ContainerImageNotFound", map[string]interface{}{
			"repository": repository, "tag": tag,
		}))
	case strings.Contains(message, "HTTP 429") || strings.Contains(lower, "too many requests"):
		return errors.New(i18n.GetMsgWithMap("ContainerImageRegistryRateLimited", map[string]interface{}{
			"repository": repository,
		}))
	default:
		return errors.New(i18n.GetMsgWithMap("ContainerImageRegistryUnreachable", map[string]interface{}{
			"repository": repository, "error": message,
		}))
	}
}

// CheckContainerImageUpdate checks the registry for one container without a proxy gate.
func CheckContainerImageUpdate(containerID string) (model.ContainerImageCheckUpdate, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cli, err := newImageCheckUpdateDockerClient()
	if err != nil {
		return model.ContainerImageCheckUpdate{}, err
	}
	defer cli.Close()
	containers, err := cli.ContainerList(ctx, container.ListOptions{All: true})
	if err != nil {
		return model.ContainerImageCheckUpdate{}, err
	}
	var target container.Summary
	for _, item := range containers {
		name := ""
		if len(item.Names) > 0 {
			name = strings.TrimPrefix(item.Names[0], "/")
		}
		if item.ID == containerID || name == containerID {
			target = item
			break
		}
	}
	if target.ID == "" {
		return model.ContainerImageCheckUpdate{}, fmt.Errorf("container %s not found", containerID)
	}
	httpClient, err := newImageCheckUpdateHTTPClient()
	if err != nil {
		return model.ContainerImageCheckUpdate{}, err
	}
	if httpClient.Transport != nil {
		defer httpClient.CloseIdleConnections()
	}
	cache := imageCheckUpdateCache{
		httpClient:   httpClient,
		repositories: map[string]*imageCheckUpdateRepository{},
		targets:      map[imageCheckUpdateTargetKey]imageCheckUpdateTargetResult{},
		credentials:  map[string][2]string{},
	}
	ref, supported := dockerhub.ParseReference(target.Image)
	record, checkErr := checkContainerImageUpdate(ctx, cli, target, ref, supported, &cache)
	record.ContainerID, record.ImageName = target.ID, target.Image
	if checkErr != nil {
		record.CheckStatus, record.CheckError = "failed", checkErr.Error()
	}
	if err := global.DB.Clauses(clause.OnConflict{UpdateAll: true}).Create(&record).Error; err != nil {
		return record, err
	}
	// A manual check clears a previous ignore for this container.
	if err := global.DB.Where("container_id = ?", target.ID).Delete(&model.ContainerImageIgnoreUpdate{}).Error; err != nil {
		global.LOG.Warnf("clear ignored image update for %s: %v", target.ID, err)
	}
	return record, nil
}

// IgnoreContainerImageUpdate persists an ignore for the container's current image.
func IgnoreContainerImageUpdate(containerID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cli, err := newImageCheckUpdateDockerClient()
	if err != nil {
		return err
	}
	defer cli.Close()
	info, err := cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return err
	}
	record := model.ContainerImageIgnoreUpdate{
		ContainerID: info.ID,
		ImageID:     info.Image,
		UpdatedAt:   time.Now(),
	}
	if info.Config != nil {
		record.ImageName = info.Config.Image
	}
	return global.DB.Clauses(clause.OnConflict{UpdateAll: true}).Create(&record).Error
}
