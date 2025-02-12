package execution

import (
	"SimpleNotificationService/storage/mariadb/operation"
	"database/sql"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

const latest string = "latest"
const oldest string = "oldest"
const defaultSchema string = "SCHEMA_INIT"

const createDBCmd string = "CREATE DATABASE %s"
const useDBCMd string = "USE %s"

// Execution ...
type Execution struct {
	mg *gormigrate.Gormigrate
	op *operation.Operation

	conn *gorm.DB
	db   *sql.DB
}

func (e *Execution) Set(mg *gormigrate.Gormigrate, op *operation.Operation, conn *gorm.DB) {
	e.mg = mg
	e.op = op
	e.conn = conn
	e.db, _ = conn.DB()
}
