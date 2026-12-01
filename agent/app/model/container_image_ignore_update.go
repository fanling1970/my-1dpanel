package model

import "time"

// ContainerImageIgnoreUpdate remembers an ignored image update for the exact image a container used.
// A later image change makes the ignore expire, because ImageID no longer matches.
type ContainerImageIgnoreUpdate struct {
	ContainerID string    `gorm:"primaryKey" json:"containerID"`
	ImageID     string    `json:"imageID"`
	ImageName   string    `json:"imageName"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (ContainerImageIgnoreUpdate) TableName() string { return "container_image_ignore_updates" }
