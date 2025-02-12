package execution

import (
	"SimpleNotificationService/storage/common"
	v "SimpleNotificationService/storage/versions"
)

// ListMigrationMap returns all of migration versions which can be used from registered list
// and the value of current is which version is using in currently.
func (e Execution) ListMigrationMap() (current string, versions []string, err error) {
	current, versions = defaultSchema, []string{defaultSchema}
	var records []*common.Migration
	records, err = e.op.ListMigrations()
	if err != nil {
		return "", nil, err
	}
	for _, version := range v.Get() {
		versions = append(versions, version.ID)
	}
	if len(records) > 1 {
		current = records[len(records)-2].ID
	}
	return current, versions, nil
}
