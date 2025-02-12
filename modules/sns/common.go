package sns

type (
	// InputBase ...
	InputBase struct {
		BaseInfo BaseInfo
		_        struct{}
	}
	// BaseInfo ...
	BaseInfo struct {
		ProjectID string
		UserID    string
		RequestID string
		_         struct{}
	}
	// Subscription ...
	Subscription struct {
		TopicID        string
		SubscriptionID string
		Endpoint       string
		Protocol       string
		Owner          string
		_              struct{}
	}
)

const (
	_topicNotExistError                = "topic name '%s' does not exist in projectID '%s'"
	_subscriptionNotFoundErrMessage    = "subscriptionID '%s' doesn't exist in topic name '%s'"
	_duplicatedKeysError               = "Invalid parameter: Duplicated keys are not allowed"
	_jsonUnmarshalErr                  = "json.Unmarshal fail"
	_unsubscribePendingConfirmationErr = "cannot unsubscribe a subscription that is pending confirmation"
)
