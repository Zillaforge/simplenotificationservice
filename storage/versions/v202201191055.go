package versions

import (
	"SimpleNotificationService/storage/tables"
	"reflect"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/migrator"
)

func v202201191055() *gormigrate.Migration {
	subscriptionTable := &tables.Subscription{}
	addOrDeleteColumnsForSubscription := struct {
		AuthenticateOnUnsubscribe bool `gorm:"not null;type:TINYINT(1);default:0;after:confirmed"`
	}{}

	return &gormigrate.Migration{
		ID: "202201191055",
		Migrate: func(tx *gorm.DB) error {
			//add column named AuthenticateOnUnsubscribe
			subscriptionTableName, _ := getTableName(tx, subscriptionTable)
			tx.Table(subscriptionTableName)
			migrator := customMigrator{
				Migrator: migrator.Migrator{
					Config: migrator.Config{
						DB:        tx,
						Dialector: tx.Dialector,
					},
				},
			}
			subscriptionTypeOf := reflect.TypeOf(addOrDeleteColumnsForSubscription)
			if err := migrator.AddColumn(addOrDeleteColumnsForSubscription, subscriptionTypeOf.Field(0).Name); err != nil {
				return err
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			//drop column AuthenticateOnUnsubscribe
			subscriptionTableName, _ := getTableName(tx, subscriptionTable)
			tx.Table(subscriptionTableName)
			migrator := customMigrator{
				Migrator: migrator.Migrator{
					Config: migrator.Config{
						DB:        tx,
						Dialector: tx.Dialector,
					},
				},
			}
			subscriptionTypeOf := reflect.TypeOf(addOrDeleteColumnsForSubscription)
			if err := migrator.DropColumn(addOrDeleteColumnsForSubscription, subscriptionTypeOf.Field(0).Name); err != nil {
				return err
			}
			return nil
		},
	}
}
