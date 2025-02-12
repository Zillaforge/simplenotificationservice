package execution

import (
	"database/sql"
	"fmt"
	"reflect"
	"time"

	"SimpleNotificationService/storage/mariadb/common"
	"SimpleNotificationService/storage/tables"
	"SimpleNotificationService/storage/versions"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

const ENDPOINT string = "%s:%s@tcp(%s:%d)/%s?charset=utf8&timeout=%ds&parseTime=true&loc=Local"

type ConnectInput struct {
	Account      string
	Password     string
	IP           string
	Port         int
	Timeout      int
	MaxOpenConns int
	MaxLifetime  int
	MaxIdleConns int
	DBName       string
}

func (e *Execution) Connect(input ConnectInput) (conn *gorm.DB, err error) {
	e.conn, err = connect(input)
	e.mg = gormigrate.New(e.conn, &gormigrate.Options{TableName: tables.Migrate}, versions.Get())
	if err != nil {
		if reflect.ValueOf(err).Elem().FieldByName("Number").Uint() == common.ER_BAD_DB_ERROR {
			close(e.conn)
			dbname := input.DBName
			{
				input.DBName = ""
				conn, err := connect(input)
				if err != nil {
					return nil, err
				}
				if err = conn.Exec(fmt.Sprintf(createDBCmd, dbname)).Error; err != nil {
					return nil, err
				}
				close(conn)
			}
			{
				input.DBName = dbname
				if e.conn, err = connect(input); err != nil {
					return nil, err
				}
				if err = e.Sync(); err != nil {
					return nil, err
				}
			}
		} else {
			return nil, err
		}
	}
	return e.conn, nil
}

func connect(input ConnectInput) (conn *gorm.DB, err error) {
	endpoint := fmt.Sprintf(ENDPOINT, input.Account, input.Password, input.IP, input.Port, input.DBName, input.Timeout)
	conn, err = gorm.Open(mysql.Open(endpoint), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: logger.Default.LogMode((logger.Silent)),
	})
	if err != nil {
		return conn, err
	}
	var db *sql.DB
	db, err = conn.DB()
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(input.MaxOpenConns)
	db.SetConnMaxIdleTime(time.Duration(input.MaxLifetime) * time.Second)
	db.SetMaxIdleConns(input.MaxIdleConns)
	return conn, nil
}

// Close the database
func close(conn *gorm.DB) {
	if conn != nil {
		if db, _ := conn.DB(); db != nil {
			db.Close()
		}
	}
}
