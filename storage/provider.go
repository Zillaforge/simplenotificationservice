package storage

import (
	"SimpleNotificationService/storage/common"
	"SimpleNotificationService/storage/mariadb"
	"fmt"

	"github.com/Zillaforge/toolkits/mviper"
)

const (
	MariaDB string = "mariadb"
)

// Provider extends common.Excutions and common.Operations interface
type Provider struct {
	Exec common.Executions
	Op   common.Operations
}

var provider Provider

// New creates a storage provider and store it in global provider variable
func New(kind string) {
	switch kind {
	case MariaDB:
		mariadbProvider, err := mariadb.New(&mariadb.NewMariadbInput{
			Account:      mviper.GetString("storage.mariadb.account"),
			Password:     mviper.GetString("storage.mariadb.password"),
			IP:           mviper.GetString("storage.mariadb.ip"),
			Port:         mviper.GetInt("storage.mariadb.port"),
			DBName:       mviper.GetString("storage.mariadb.name"),
			Timeout:      mviper.GetInt("storage.mariadb.timeout"),
			MaxOpenConns: mviper.GetInt("storage.mariadb.max_open_conns"),
			MaxLifetime:  mviper.GetInt("storage.mariadb.conn_max_lifetime"),
			MaxIdleConns: mviper.GetInt("storage.mariadb.max_idle_conns"),
		})
		if err != nil {
			panic(err)
		}
		provider.Exec = mariadbProvider.Exec
		provider.Op = mariadbProvider.Op
	default:
		panic(fmt.Sprintf("%s storage type is not supported.", kind))
	}
}

// Replace replaces global provider by p
func Replace(p Provider) {
	provider = p
}

// Use returns operations interface which is a set of custom-functions
func Use() (op common.Operations) {
	return provider.Op
}

// Exec returns executions interface which is a set of storage kernel functions
func Exec() (exec common.Executions) {
	return provider.Exec
}
