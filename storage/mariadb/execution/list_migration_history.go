package execution

import (
	"SimpleNotificationService/storage/common"
)

// ListMigrationHistory returns all of migration versions which are stored in database
func (e Execution) ListMigrationHistory() (versions []*string, err error) {
	var records []*common.Migration
	records, err = e.op.ListMigrations()
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		versions = append(versions, &record.ID)
	}
	return versions, nil
}
