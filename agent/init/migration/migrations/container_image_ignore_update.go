package migrations

import (
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var AddContainerImageIgnoreUpdate = &gormigrate.Migration{
	ID: "20261115-container-image-ignore-updates",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.ContainerImageIgnoreUpdate{})
	},
}
