package versions

import (
	"SimpleNotificationService/storage/tables"
	"reflect"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/migrator"
)

func v202112291433() *gormigrate.Migration {
	topicTable := &tables.Topic{}
	addOrDeleteColumnsForTopic := struct {
		DeliveryPolicy datatypes.JSON `gorm:"check:json_valid(delivery_policy);default:'{}';after:display_name"`
		Policy         datatypes.JSON `gorm:"check:json_valid(policy);default:'{}';after:delivery_policy"`
	}{}
	subscriptionTable := &tables.Subscription{}
	addOrDeleteColumnsForSubscription := struct {
		Pending bool `gorm:"not null;type:TINYINT(1);default:0;after:raw_message_delivery"`
		Deleted bool `gorm:"not null;type:TINYINT(1);default:0;after:pending"`
	}{}
	renameUserIDToCreator := struct {
		UserID  string // Old Column Name
		Creator string // New Column Name
	}{}
	renameConfirmToConfirmed := struct {
		Confirm   bool // Old Column Name
		Confirmed bool // New Column Name
	}{}
	return &gormigrate.Migration{
		ID: "202112291433",
		Migrate: func(tx *gorm.DB) (err error) {
			topicTableName, _ := getTableName(tx, topicTable)
			tx.Table(topicTableName)
			migrator := customMigrator{
				Migrator: migrator.Migrator{
					Config: migrator.Config{
						DB:        tx,
						Dialector: tx.Dialector,
					},
				},
			}
			topicTypeOf := reflect.TypeOf(addOrDeleteColumnsForTopic)
			for i := 0; i < topicTypeOf.NumField(); i++ {
				if err = migrator.AddColumn(addOrDeleteColumnsForTopic, topicTypeOf.Field(i).Name); err != nil {
					return err
				}
			}
			subscriptionTableName, _ := getTableName(tx, subscriptionTable)
			migrator.Migrator.Config.DB.Table(subscriptionTableName)
			subscriptionTypeOf := reflect.TypeOf(addOrDeleteColumnsForSubscription)
			for i := 0; i < subscriptionTypeOf.NumField(); i++ {
				if err = migrator.AddColumn(addOrDeleteColumnsForSubscription, subscriptionTypeOf.Field(i).Name); err != nil {
					return err
				}
			}
			renameUserIDToCreatorTypeOf := reflect.TypeOf(renameUserIDToCreator)
			if renameUserIDToCreatorTypeOf.NumField() == 2 {
				if err = migrator.RenameColumn(
					renameUserIDToCreator,
					renameUserIDToCreatorTypeOf.Field(0).Name,
					renameUserIDToCreatorTypeOf.Field(1).Name); err != nil {
					return err
				}
			}
			renameConfirmToConfirmedTypeOf := reflect.TypeOf(renameConfirmToConfirmed)
			if renameUserIDToCreatorTypeOf.NumField() == 2 {
				if err = migrator.RenameColumn(
					renameConfirmToConfirmed,
					renameConfirmToConfirmedTypeOf.Field(0).Name,
					renameConfirmToConfirmedTypeOf.Field(1).Name); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) (err error) {
			topicTableName, _ := getTableName(tx, topicTable)
			tx.Table(topicTableName)
			migrator := customMigrator{
				Migrator: migrator.Migrator{
					Config: migrator.Config{
						DB:        tx,
						Dialector: tx.Dialector,
					},
				},
			}
			topicTypeOf := reflect.TypeOf(addOrDeleteColumnsForTopic)
			for i := 0; i < topicTypeOf.NumField(); i++ {
				if err = migrator.DropColumn(addOrDeleteColumnsForTopic, topicTypeOf.Field(i).Name); err != nil {
					return err
				}
			}
			subscriptionTableName, _ := getTableName(tx, subscriptionTable)
			migrator.Migrator.Config.DB.Table(subscriptionTableName)
			subscriptionTypeOf := reflect.TypeOf(addOrDeleteColumnsForSubscription)
			for i := 0; i < subscriptionTypeOf.NumField(); i++ {
				if err = migrator.DropColumn(addOrDeleteColumnsForSubscription, subscriptionTypeOf.Field(i).Name); err != nil {
					return err
				}
			}
			renameUserIDToCreatorTypeOf := reflect.TypeOf(renameUserIDToCreator)
			if renameUserIDToCreatorTypeOf.NumField() == 2 {
				if err = migrator.RenameColumn(
					renameUserIDToCreator,
					renameUserIDToCreatorTypeOf.Field(1).Name,
					renameUserIDToCreatorTypeOf.Field(0).Name); err != nil {
					return err
				}
			}
			renameConfirmToConfirmedTypeOf := reflect.TypeOf(renameConfirmToConfirmed)
			if renameUserIDToCreatorTypeOf.NumField() == 2 {
				if err = migrator.RenameColumn(
					renameConfirmToConfirmed,
					renameConfirmToConfirmedTypeOf.Field(1).Name,
					renameConfirmToConfirmedTypeOf.Field(0).Name); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
