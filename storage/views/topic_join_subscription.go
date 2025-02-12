package views

import (
	"fmt"
)

const (
	viewName = "topic_join_subscription"
)

// TopicJoinSubscriptionView ...
func TopicJoinSubscriptionView() string {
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

// TopicJoinSubscription ...
type TopicJoinSubscription struct {
	ID             int
	TopicName      string
	ProjectID      string
	SubscriptionID string
	Protocol       string
	Endpoint       string
	Pending        bool
	Deleted        bool
	Confirmed      bool
	Creator        string
	_              struct{}
}
