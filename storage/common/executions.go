package common

// Executions defines a set of storage kernel functions
type Executions interface {
	Close() (err error)
	IsConnecting() (err error)
	Sync() (err error)
	Migrate(version string) (err error)
	Rollback() (err error)
	ListMigrationMap() (current string, versions []string, err error)
	ListMigrationHistory() (versions []*string, err error)
	AutoMigration() (err error)
}
