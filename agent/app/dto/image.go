package dto

import "time"

type ImageRemoteSearch struct {
	Query    string `json:"query" validate:"required,max=256"`
	Page     int    `json:"page" validate:"required,min=1"`
	PageSize int    `json:"pageSize" validate:"required,min=1,max=100"`
}

type PageImage struct {
	PageInfo
	Name    string `json:"name"`
	OrderBy string `json:"orderBy" validate:"required,oneof=size tags createdAt isUsed"`
	Order   string `json:"order" validate:"required,oneof=null ascending descending"`
}

type ImageInfo struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
	IsUsed    bool      `json:"isUsed"`
	Tags      []string  `json:"tags"`
	Size      int64     `json:"size"`

	IsPinned    bool   `json:"isPinned"`
	Description string `json:"description"`
}

type ImageLoad struct {
	TaskID string   `json:"taskID"`
	Paths  []string `json:"paths" validate:"required,dive,required"`
}

type ImageBuild struct {
	TaskID     string   `json:"taskID"`
	From       string   `json:"from" validate:"required"`
	Name       string   `json:"name" validate:"required"`
	Dockerfile string   `json:"dockerfile" validate:"required"`
	Tags       []string `json:"tags"`
	Args       []string `json:"args"`
}

type ImagePull struct {
	TaskID    string   `json:"taskID"`
	RepoID    uint     `json:"repoID"`
	ImageName []string `json:"imageName" validate:"required"`
}

type ImageTag struct {
	SourceID string   `json:"sourceID" validate:"required"`
	Tags     []string `json:"tags" validate:"required"`
}

type ImagePush struct {
	TaskID  string `json:"taskID"`
	RepoID  uint   `json:"repoID" validate:"required"`
	TagName string `json:"tagName" validate:"required"`
	Name    string `json:"name" validate:"required"`
}

type ImageSave struct {
	TaskID  string `json:"taskID"`
	TagName string `json:"tagName" validate:"required"`
	Path    string `json:"path" validate:"required"`
	Name    string `json:"name" validate:"required"`
}

type ImageInspectReq struct {
	Name string `json:"name" validate:"required"`
}

type ImageInspectHistory struct {
	Size    int64  `json:"size"`
	Time    string `json:"time"`
	Message string `json:"message"`
	Layer   string `json:"layer"`
}

type ImageInspectInfo struct {
	ID           string                `json:"id"`
	RepoTags     []string              `json:"repoTags"`
	RepoDigests  []string              `json:"repoDigests"`
	Size         int64                 `json:"size"`
	Created      string                `json:"created"`
	Architecture string                `json:"architecture"`
	Os           string                `json:"os"`
	Cmd          []string              `json:"cmd"`
	Entrypoint   []string              `json:"entrypoint"`
	ExposedPorts []string              `json:"exposedPorts"`
	Volumes      []string              `json:"volumes"`
	Env          []string              `json:"env"`
	Labels       map[string]string     `json:"labels"`
	History      []ImageInspectHistory `json:"history"`
}
