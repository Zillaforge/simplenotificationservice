package versions

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

const (
	viewName = "topic_join_subscription"
)

func v202201051744() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202201051744",
		Migrate: func(tx *gorm.DB) error {
			// create topic_join_subscription view
			if err := tx.Exec(genTopicJoinSubscriptionViewSQLSyntax()); err != nil {
				return err.Error
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// drop topic_join_subscription view
			if err := tx.Exec(fmt.Sprintf("drop View %s", viewName)); err != nil {
				return err.Error
			}
			return nil
		},
	}
}

func genTopicJoinSubscriptionViewSQLSyntax() string {
	return fmt.Sprintf(`
	CREATE VIEW %s AS SELECT
    	a.id,
    	a.name AS topic_name,
    	a.project_id,
    	b.id AS subscription_id,
    	b.protocol,
    	b.endpoint,
    	b.pending,
    	b.deleted,
    	b.confirmed,
    	b.creator
	FROM
    	topic AS a
	INNER JOIN subscription AS b
	ON
    	a.id = b.topic_id
	`, viewName)
}
