package controller

import (
	"SimpleNotificationService/modules/deliverypolicy"
	"SimpleNotificationService/utility/request/binding"
	"SimpleNotificationService/utility/request/binding/handler"
	"SimpleNotificationService/utility/validator"
	"encoding/json"
	"errors"
	"reflect"
)

// Custombinding ...
var Custombinding binding.QueryBinding

// AttributeEntity is defined for `CreateTopic` operation
type AttributeEntity struct {
	Key   string `sns:"key" xml:"key"`
	Value string `sns:"value" xml:"value"`
}

// TagEntity is defined for `CreateTopic` operation
type TagEntity struct {
	Key   string `sns:"Key"`
	Value string `sns:"Value"`
}
type TagKeyEntity struct {
	Key string
}

// MsgAttributeEntry
type MsgAttributeEntry struct {
	Name        string `sns:"Name"`
	DataType    string `sns:"Value.DataType"`
	StringValue string `sns:"Value.StringValue"`
}

// ResponseMetadata for all of operation responses
type ResponseMetadata struct {
	RequestID string `xml:"RequestId"`
}

func init() {
	Custombinding = binding.New()
	h := handler.QueryBindingHandler{}
	Custombinding.AddHandler(h.SNSQueryArray)
	registerCustomValidators()
}

func registerCustomValidators() {
	customValidator := validator.CustomValidator{}
	for tag, f := range map[string]func(v reflect.Value) (err error){
		"policy": func(v reflect.Value) (err error) {
			if json.Valid([]byte(v.String())) {
				return nil
			}
			return errors.New("it's not a json format")
		},
		"topic_delivery_policy": func(v reflect.Value) (err error) {
			topicDeliveryPolicy := deliverypolicy.TopicDeliveryPolicy{}
			return topicDeliveryPolicy.Valid([]byte(v.String()))
		},
	} {
		customValidator.Register(tag, customValidator.NewValidateFunc(f))
	}
}
