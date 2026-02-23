package deliverypolicy

import (
	cnt "SimpleNotificationService/constants"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/Zillaforge/toolkits/mviper"
)

type RetryStage int

const (
	ImmediateEnum RetryStage = iota
	PreBackoffEnum
	BackoffEnum
	PostBackoffEnum
	CompletedEnum

	BackOffArithmetic  string = "arithmetic"
	BackOffExponential string = "exponential"
	BackOffGeometric   string = "geometric"
	BackOffLinear      string = "linear"
)

type TopicDeliveryPolicy struct {
	Http struct {
		DefaultHealthyRetryPolicy struct {
			NumRetries         int    `json:"numRetries" validate:"gte=0,lte=100"`
			NumNoDelayRetries  int    `json:"numNoDelayRetries" validate:"gte=0,ltefield=NumRetries"`
			MinDelayTarget     int    `json:"minDelayTarget" validate:"gte=1,ltefield=MaxDelayTarget"`
			MaxDelayTarget     int    `json:"maxDelayTarget" validate:"lte=3600,gtefield=MinDelayTarget"`
			NumMinDelayRetries int    `json:"numMinDelayRetries" validate:"gte=0,ltefield=NumRetries"`
			NumMaxDelayRetries int    `json:"numMaxDelayRetries" validate:"gte=0,ltefield=NumRetries"`
			BackoffFunction    string `json:"backoffFunction"`
		} `json:"defaultHealthyRetryPolicy"`
		DisableSubscriptionOverrides bool `json:"disableSubscriptionOverrides"`
	} `json:"http"`
}

func (j *TopicDeliveryPolicy) Valid(data []byte) (err error) {
	if string(data) == "{}" {
		return nil
	}
	return json.Unmarshal(data, j)
}

func (j *TopicDeliveryPolicy) UnmarshalJSON(data []byte) (err error) {
	required := struct {
		Http *struct {
			DefaultHealthyRetryPolicy *struct {
				NumRetries     *int `json:"numRetries"`
				MinDelayTarget *int `json:"minDelayTarget"`
				MaxDelayTarget *int `json:"maxDelayTarget"`
			} `json:"defaultHealthyRetryPolicy"`
		} `json:"http"`
	}{}

	all := struct {
		Http struct {
			DefaultHealthyRetryPolicy struct {
				NumRetries         int    `json:"numRetries"`
				NumNoDelayRetries  int    `json:"numNoDelayRetries"`
				MinDelayTarget     int    `json:"minDelayTarget"`
				MaxDelayTarget     int    `json:"maxDelayTarget"`
				NumMinDelayRetries int    `json:"numMinDelayRetries"`
				NumMaxDelayRetries int    `json:"numMaxDelayRetries"`
				BackoffFunction    string `json:"backoffFunction"`
			} `json:"defaultHealthyRetryPolicy"`
			DisableSubscriptionOverrides bool `json:"disableSubscriptionOverrides"`
		} `json:"http"`
	}{}

	err = json.Unmarshal(data, &required)
	if err != nil {
		return err
	}
	if required.Http == nil {
		return fmt.Errorf(cnt.InvalidParameterErr)
	}
	if required.Http.DefaultHealthyRetryPolicy == nil {
		return fmt.Errorf(cnt.InvalidParameterErr)
	}
	if required.Http.DefaultHealthyRetryPolicy.NumRetries == nil {
		return fmt.Errorf(cnt.InvalidParameterErr)
	}
	if required.Http.DefaultHealthyRetryPolicy.MinDelayTarget == nil {
		return fmt.Errorf(cnt.InvalidParameterErr)
	}
	if required.Http.DefaultHealthyRetryPolicy.MaxDelayTarget == nil {
		return fmt.Errorf(cnt.InvalidParameterErr)
	}

	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	err = dec.Decode(&all)
	if err != nil {
		return err
	}
	switch all.Http.DefaultHealthyRetryPolicy.BackoffFunction {
	case BackOffArithmetic, BackOffExponential, BackOffGeometric, BackOffLinear:
	case "":
		all.Http.DefaultHealthyRetryPolicy.BackoffFunction = BackOffLinear
	default:
		return fmt.Errorf(cnt.InvalidParameterErr)
	}

	j.Http.DefaultHealthyRetryPolicy.NumRetries = all.Http.DefaultHealthyRetryPolicy.NumRetries
	j.Http.DefaultHealthyRetryPolicy.NumNoDelayRetries = all.Http.DefaultHealthyRetryPolicy.NumNoDelayRetries
	j.Http.DefaultHealthyRetryPolicy.MinDelayTarget = all.Http.DefaultHealthyRetryPolicy.MinDelayTarget
	j.Http.DefaultHealthyRetryPolicy.MaxDelayTarget = all.Http.DefaultHealthyRetryPolicy.MaxDelayTarget
	j.Http.DefaultHealthyRetryPolicy.NumMinDelayRetries = all.Http.DefaultHealthyRetryPolicy.NumMinDelayRetries
	j.Http.DefaultHealthyRetryPolicy.NumMaxDelayRetries = all.Http.DefaultHealthyRetryPolicy.NumMaxDelayRetries
	j.Http.DefaultHealthyRetryPolicy.BackoffFunction = all.Http.DefaultHealthyRetryPolicy.BackoffFunction
	j.Http.DisableSubscriptionOverrides = all.Http.DisableSubscriptionOverrides

	v := validator.New()
	err = v.Struct(j)
	if err != nil {
		return err
	}
	return nil
}

/*
  getTopicEffectiveDeliveryPolicy
  - 若字串為 {}，則表示 user 沒有設定 DeliveryPolicy，使用預設 policy.topic_delivery_policy
  - 若長度小於2，表示格式不正確，回傳 err
  - 其餘則表示 user 有設定 DeliveryPolicy，回傳 DB 欄位 DeliveryPolicy
*/
func (j *TopicDeliveryPolicy) GetTopicEffectiveDeliveryPolicy(checkData string) (result string, err error) {
	if checkData == "{}" {
		// use default topic_delivery_policy
		defaultDeliveryPolicyInfo := []byte(mviper.GetString("policy.topic_delivery_policy"))

		buffer := new(bytes.Buffer)
		// remove all spaces, newlines, tabs
		if err := json.Compact(buffer, defaultDeliveryPolicyInfo); err != nil {
			return "", err
		}
		return buffer.String(), err
	} else if len(checkData) < 2 {
		return "", errors.New(cnt.DeliveryPolicyErr)
	}
	return checkData, nil
}
