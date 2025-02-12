package mariadb

import (
	"SimpleNotificationService/storage/mariadb/execution"
	"SimpleNotificationService/storage/mariadb/operation"
	"SimpleNotificationService/storage/tables"
	"SimpleNotificationService/storage/versions"
	"database/sql"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type Provider struct {
	conn *gorm.DB
	db   *sql.DB
	mg   *gormigrate.Gormigrate

	Exec execution.Execution
	Op   operation.Operation
}

type NewMariadbInput struct {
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

// New creates a new mariadb connetion and checking the endpoint is avaliable
func New(input *NewMariadbInput) (provider Provider, err error) {
	provider = Provider{}
	provider.conn, err = provider.Exec.Connect(execution.ConnectInput{
		Account:      input.Account,
		Password:     input.Password,
		IP:           input.IP,
		Port:         input.Port,
		Timeout:      input.Timeout,
		DBName:       input.DBName,
		MaxOpenConns: input.MaxOpenConns,
		MaxLifetime:  input.MaxLifetime,
		MaxIdleConns: input.MaxIdleConns,
	})
	if err != nil {
		return provider, err
	}
	provider.db, err = provider.conn.DB()
	if err != nil {
		return provider, err
	}
	provider.mg = gormigrate.New(provider.conn, &gormigrate.Options{TableName: tables.Migrate}, versions.Get())
	provider.Op.Set(provider.conn)
	provider.Exec.Set(provider.mg, &provider.Op, provider.conn)
	return provider, nil
}
