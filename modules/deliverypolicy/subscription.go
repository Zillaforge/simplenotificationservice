package deliverypolicy

import (
	cnt "SimpleNotificationService/constants"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/Zillaforge/toolkits/mviper"
)

type SubscriptionDeliveryPolicy struct {
	HealthyRetryPolicy struct {
		NumRetries         int    `json:"numRetries" validate:"gte=0,lte=100"`
		NumNoDelayRetries  int    `json:"numNoDelayRetries" validate:"gte=0,ltefield=NumRetries"`
		MinDelayTarget     int    `json:"minDelayTarget" validate:"gte=1,ltefield=MaxDelayTarget"`
		MaxDelayTarget     int    `json:"maxDelayTarget" validate:"lte=3600,gtefield=MinDelayTarget"`
		NumMinDelayRetries int    `json:"numMinDelayRetries" validate:"gte=0,ltefield=NumRetries"`
		NumMaxDelayRetries int    `json:"numMaxDelayRetries" validate:"gte=0,ltefield=NumRetries"`
		BackoffFunction    string `json:"backoffFunction"`
	} `json:"healthyRetryPolicy"`
	ThrottlePolicy *struct {
		MaxReceivesPerSecond int `json:"maxReceivesPerSecond,omitempty"`
	} `json:"throttlePolicy"`
	Guaranteed bool `json:"guaranteed"`
}

func (j *SubscriptionDeliveryPolicy) Valid(data []byte) (err error) {
	if string(data) == "{}" {
		return nil
	}
	return json.Unmarshal(data, j)
}

func (j *SubscriptionDeliveryPolicy) UnmarshalJSON(data []byte) (err error) {
	required := struct {
		HealthyRetryPolicy *struct {
			NumRetries         *int `json:"numRetries"`
			MinDelayTarget     *int `json:"minDelayTarget"`
			MaxDelayTarget     *int `json:"maxDelayTarget"`
			NumMinDelayRetries *int `json:"numMinDelayRetries"`
			NumMaxDelayRetries *int `json:"numMaxDelayRetries"`
			NumNoDelayRetries  *int `json:"numNoDelayRetries"`
		} `json:"healthyRetryPolicy"`
		ThrottlePolicy *struct {
			MaxReceivesPerSecond *int `json:"maxReceivesPerSecond"`
		} `json:"throttlePolicy"`
	}{}

	all := struct {
		HealthyRetryPolicy struct {
			NumRetries         int    `json:"numRetries"`
			NumNoDelayRetries  int    `json:"numNoDelayRetries"`
			MinDelayTarget     int    `json:"minDelayTarget"`
			MaxDelayTarget     int    `json:"maxDelayTarget"`
			NumMinDelayRetries int    `json:"numMinDelayRetries"`
			NumMaxDelayRetries int    `json:"numMaxDelayRetries"`
			BackoffFunction    string `json:"backoffFunction"`
		} `json:"healthyRetryPolicy"`
		ThrottlePolicy struct {
			MaxReceivesPerSecond int `json:"maxReceivesPerSecond"`
		} `json:"throttlePolicy"`
		Guaranteed bool `json:"guaranteed"`
	}{}

	err = json.Unmarshal(data, &required)

	if err != nil {
		return err
	}

	if required.HealthyRetryPolicy == nil {
		return fmt.Errorf(cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy is nil")
	}

	if required.HealthyRetryPolicy.NumRetries == nil {
		return fmt.Errorf(cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.NumRetries must be specified")
	}
	if required.HealthyRetryPolicy.MinDelayTarget == nil {
		return fmt.Errorf(cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.MinDelayTarget must be specified")
	}
	if required.HealthyRetryPolicy.MaxDelayTarget == nil {
		return fmt.Errorf(cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :HealthyRetryPolicy.MaxDelayTarget must be specified")
	}

	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	err = dec.Decode(&all)
	if err != nil {
		return err
	}
	switch all.HealthyRetryPolicy.BackoffFunction {
	case BackOffArithmetic, BackOffExponential, BackOffGeometric, BackOffLinear:
	case "":
		all.HealthyRetryPolicy.BackoffFunction = BackOffLinear
	default:
		return fmt.Errorf("%s: backoff function: %s", cnt.InvalidParameterErr, all.HealthyRetryPolicy.BackoffFunction)
	}

	j.HealthyRetryPolicy.NumRetries = all.HealthyRetryPolicy.NumRetries
	j.HealthyRetryPolicy.NumNoDelayRetries = all.HealthyRetryPolicy.NumNoDelayRetries
	j.HealthyRetryPolicy.MinDelayTarget = all.HealthyRetryPolicy.MinDelayTarget
	j.HealthyRetryPolicy.MaxDelayTarget = all.HealthyRetryPolicy.MaxDelayTarget
	j.HealthyRetryPolicy.NumMinDelayRetries = all.HealthyRetryPolicy.NumMinDelayRetries
	j.HealthyRetryPolicy.NumMaxDelayRetries = all.HealthyRetryPolicy.NumMaxDelayRetries
	j.HealthyRetryPolicy.BackoffFunction = all.HealthyRetryPolicy.BackoffFunction

	if required.ThrottlePolicy != nil {
		if required.ThrottlePolicy.MaxReceivesPerSecond != nil {
			// case "throttlePolicy":{"maxReceivesPerSecond":0}
			if all.ThrottlePolicy.MaxReceivesPerSecond < 1 {
				return fmt.Errorf(cnt.InvalidParameterErr + ": SubscriptionDeliveryPolicy :throttlePolicy.MaxReceivesPerSecond must be >= 1")
			}

			// maxReceivesPerSecond > 1
			j.ThrottlePolicy = SubscriptionDeliveryPolicy{ThrottlePolicy: &struct {
				MaxReceivesPerSecond int "json:\"maxReceivesPerSecond,omitempty\""
			}{}}.ThrottlePolicy
			(*j.ThrottlePolicy).MaxReceivesPerSecond = all.ThrottlePolicy.MaxReceivesPerSecond
		}
	}

	j.Guaranteed = all.Guaranteed

	v := validator.New()
	err = v.Struct(j)
	if err != nil {
		return err
	}
	return nil
}

func (j *SubscriptionDeliveryPolicy) GetSubscriptionEffectiveDeliveryPolicy(subscriptionDeliveryPolicy string, topicDeliveryPolicy string) (deliveryPolicy string, err error) {

	effectiveDeliveryPolicy := TopicDeliveryPolicy{}
	err = effectiveDeliveryPolicy.UnmarshalJSON([]byte(topicDeliveryPolicy))
	if err != nil {
		return "", err
	}

	if effectiveDeliveryPolicy.Http.DisableSubscriptionOverrides {
		// DisableSubscriptionOverrides is true, use topic DeliveryPolicy
		// convert the format of topic DeliveryPolicy to subscription DeliveryPolicy
		policy := SubscriptionDeliveryPolicy{}
		policy.HealthyRetryPolicy.NumRetries = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.NumRetries
		policy.HealthyRetryPolicy.NumNoDelayRetries = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.NumNoDelayRetries
		policy.HealthyRetryPolicy.MinDelayTarget = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.MinDelayTarget
		policy.HealthyRetryPolicy.MaxDelayTarget = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.MaxDelayTarget
		policy.HealthyRetryPolicy.NumMinDelayRetries = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.NumMinDelayRetries
		policy.HealthyRetryPolicy.NumMaxDelayRetries = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.NumMaxDelayRetries
		policy.HealthyRetryPolicy.BackoffFunction = effectiveDeliveryPolicy.Http.DefaultHealthyRetryPolicy.BackoffFunction

		subDeliveryPolicy, err := json.Marshal(policy)
		if err != nil {
			return "", err
		}
		return string(subDeliveryPolicy), nil
	} else {
		// DisableSubscriptionOverrides is false, use subscription DeliveryPolicy
		if len(subscriptionDeliveryPolicy) > 2 {
			return subscriptionDeliveryPolicy, nil
		} else {
			// subscription DeliveryPolicy is empty, use default subscription DeliveryPolicy
			buffer := new(bytes.Buffer)
			if err = json.Compact(buffer, []byte(mviper.GetString("policy.subscription_delivery_policy"))); err != nil {
				return "", err
			}
			return buffer.String(), nil
		}
	}
}
