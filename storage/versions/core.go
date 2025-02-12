package versions

import (
	"fmt"
	"reflect"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

type customMigrator struct {
	migrator.Migrator
}

// Get returns all of version which is registered.
// If you have a version that you want to register and it verison is 202112201100. It looks like below:
// func Get() (versions []*gormigrate.Migration) {
//	 return []*gormigrate.Migration{
//		v202112201100(),
//	 }
// }
func Get() (versions []*gormigrate.Migration) {
	return []*gormigrate.Migration{
		v202112291433(), v202201051744(), v202201191055(),
	}
}

func getTableName(tx *gorm.DB, value interface{}) (tableName string, err error) {
	tx.Statement.Table = ""
	if err = tx.Statement.Parse(value); err != nil {
		return "", err
	}
	return tx.Statement.Table, nil
}

func (m customMigrator) AddColumn(value interface{}, field string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		// avoid using the same name field
		f := stmt.Schema.LookUpField(field)
		if f == nil {
			return fmt.Errorf("failed to look up field with name: %s", field)
		}
		if !f.IgnoreMigration {
			field, _ := reflect.TypeOf(value).FieldByName(field)
			afterColumn := schema.ParseTagSetting(field.Tag.Get("gorm"), ";")["AFTER"]
			return m.DB.Exec(
				fmt.Sprintf("ALTER TABLE ? ADD ? ? AFTER %s", afterColumn),
				m.CurrentTable(stmt), clause.Column{Name: f.DBName}, m.DB.Migrator().FullDataTypeOf(f),
			).Error
		}
		return nil
	})
}
