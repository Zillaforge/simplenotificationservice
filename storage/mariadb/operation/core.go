package operation

import (
	"SimpleNotificationService/storage/tables"
	"SimpleNotificationService/storage/views"
	"reflect"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var _columnMap map[string]string = make(map[string]string)

// Operation ...
type Operation struct {
	conn *gorm.DB
}

func (o *Operation) Set(conn *gorm.DB) {
	o.conn = conn
	for _, table := range []interface{}{tables.Topic{}, tables.Subscription{}, views.TopicJoinSubscription{}} {
		setColumnMap(conn, table)
	}
}

func setColumnMap(conn *gorm.DB, table interface{}) (err error) {
	t := reflect.TypeOf(table)
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Name != "_" {
			_columnMap[t.Field(i).Name] = schema.NamingStrategy{}.ColumnName("", t.Field(i).Name)
		}
	}
	return nil
}

func queryConvertion(input interface{}) (output map[string]interface{}) {
	t, v := reflect.TypeOf(input), reflect.ValueOf(input)
	output = make(map[string]interface{})
	for i := 0; i < v.NumField(); i++ {
		if !v.Field(i).IsZero() {
			output[_columnMap[t.Field(i).Name]] = v.Field(i).Interface()
		}
	}
	return output
}

func GetTableName(table interface{}) (tableName string) {
	names := strings.Split(reflect.TypeOf(table).String(), ".")
	name := names[len(names)-1]
	return schema.NamingStrategy{
		SingularTable: true,
	}.TableName(name)
}
