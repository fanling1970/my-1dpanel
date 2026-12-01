package migrations

import (
	"github.com/1Panel-dev/1Panel/agent/app/model"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var AddComposeDescription = &gormigrate.Migration{
	ID: "20261115-add-compose-description",
	Migrate: func(tx *gorm.DB) error {
		return tx.AutoMigrate(&model.Compose{})
	},
}
