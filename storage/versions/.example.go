package versions

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func v202112201100() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202112201100",
		Migrate: func(tx *gorm.DB) (err error) {
			fmt.Println("To do version 202112201100 migrate")
			return nil
		},
		Rollback: func(tx *gorm.DB) (err error) {
			fmt.Println("To do version 202112201100 rollback")
			return nil
		},
	}
}
