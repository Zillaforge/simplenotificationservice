package execution

import (
	"SimpleNotificationService/storage/tables"
	"SimpleNotificationService/storage/versions"
	"SimpleNotificationService/storage/views"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// Sync ...
func (e Execution) Sync() (err error) {
	e.mg = gormigrate.New(e.conn, &gormigrate.Options{TableName: tables.Migrate}, versions.Get())
	e.mg.InitSchema(func(tx *gorm.DB) (err error) {
		if err := tx.Set("gorm:table_options", "ENGINE=InnoDB  CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci").Migrator().CreateTable(
			&tables.Topic{}, &tables.Subscription{},
		); err != nil {
			return err
		}
		// Create the default View
		if err := createView(e.conn, views.TopicJoinSubscriptionView()); err != nil {
			return err
		}
		return nil
	})

	if err = e.mg.Migrate(); err != nil {
		return err
	}
	return nil
}

func createView(tx *gorm.DB, view ...string) error {
	for _, d := range view {
		if err := tx.Exec(d).Error; err != nil {
			return err
		}
	}
	return nil
}
