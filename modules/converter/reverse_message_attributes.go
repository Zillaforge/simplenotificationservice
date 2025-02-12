package converter

import (
	cnt "SimpleNotificationService/constants"
	"encoding/json"
	"reflect"
	"strconv"

	"go.uber.org/zap"
)

type MessageAttributeValue struct {
	Type  string `json:"Type"`
	Value string `json:"Value"`
}

/*
convert message attributes value by their type
ex:

	Input:
	map[string]interface{
		"_endpoints": ["16e4b3b7-f774-491c-af02-f9efef87fa1b@email.webhook.site","http://webhook.site/f1e0c2a6-93ba-488d-a6a2-37214513a3f6"],
	}

	Output:
	map[string]interface{
		"_endpoints": {
			Type: "String.Array",
			Value: "[\"16e4b3b7-f774-491c-af02-f9efef87fa1b@email.webhook.site\",\"http://webhook.site/f1e0c2a6-93ba-488d-a6a2-37214513a3f6\"]",
		}
	}
*/
func ReverseMessageAttributes(b []byte) (msgAttrs map[string]interface{}, err error) {
	zap.L().With(
		zap.String("converter", "ReverseMessageAttributes(...)"),
	).Debug(cnt.ModuleWork)
	msgAttrsMap := map[string]interface{}{}
	err = json.Unmarshal(b, &msgAttrsMap)
	if err != nil {
		zap.L().With(
			zap.String("converter", "json.Unmarshal(...)"),
			zap.String("input", string(b)),
		).Error(err.Error())
		return
	}

	msgAttrs = map[string]interface{}{}
	for k, v := range msgAttrsMap {
		valueMap := MessageAttributeValue{}
		switch reflect.TypeOf(v).Kind() {
		case reflect.String:
			valueMap.Type = String
			valueMap.Value = v.(string)
		case reflect.Slice:
			_byte, _ := json.Marshal(v)
			valueMap.Type = StringArray
			valueMap.Value = string(_byte)
		case reflect.Float64:
			valueMap.Type = Number
			valueMap.Value = strconv.Itoa(int(v.(float64)))
		default:
			zap.L().With(
				zap.Any("reflect.TypeOf(v).Kind()", reflect.TypeOf(v).Kind()),
				zap.String("key", k),
				zap.Any("value", v),
			).Warn("invalid value type")
			continue
		}
		msgAttrs[k] = valueMap
	}

	return msgAttrs, nil
}
