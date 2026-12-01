package migrations

import (
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var AddImageRepoAccelerateUrl = &gormigrate.Migration{
	ID: "20261116-image-repo-accelerate-url",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.ImageRepo{})
	},
}
