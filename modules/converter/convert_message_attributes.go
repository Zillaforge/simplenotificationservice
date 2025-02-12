package converter

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
)

const (
	String      = "String"
	StringArray = "String.Array"
	Number      = "Number"
)

// ConvertMessageAttributes convert 'a' into 'v', 'a' should be MsgAttributeEntry with key: Name(string), DataType(string), StringValue(string) and v should be key-value map/struct
func ConvertMessageAttributes(a interface{}) (v map[string]interface{}, err error) {
	v = make(map[string]interface{})

	switch reflect.TypeOf(a).Kind() {
	case reflect.Slice:
		va := reflect.ValueOf(a)
		for i := 0; i < va.Len(); i++ {
			kv := va.Index(i)
			pv, err := parseMsgAttrs(kv.Field(1).String(), kv.Field(2).String())
			if err != nil {
				return v, fmt.Errorf("invalid input: %v", err)
			}
			v[kv.Field(0).String()] = pv
		}
	case reflect.Ptr:
		return ConvertMessageAttributes(reflect.ValueOf(a).Elem().Interface())
	default:
		return v, errors.New("invalid input type")
	}

	return v, nil
}

/*
	convert message attributes value by their type
	ex:
		Input:
		MessageAttributes.entry.1.Name: "_endpoints"
		MessageAttributes.entry.1.Value.DataType: "String.Array"
		MessageAttributes.entry.1.Value.StringValue:
		"[\"16e4b3b7-f774-491c-af02-f9efef87fa1b@email.webhook.site\",\"http://webhook.site/f1e0c2a6-93ba-488d-a6a2-37214513a3f6\"]"

		Output:
		map[string]interface{
			"_endpoints": ["16e4b3b7-f774-491c-af02-f9efef87fa1b@email.webhook.site","http://webhook.site/f1e0c2a6-93ba-488d-a6a2-37214513a3f6"],
		}
*/
// input type 't' and value 'v' to return related data
func parseMsgAttrs(t string, v string) (interface{}, error) {
	switch t {
	case String:
		return v, nil
	case StringArray:
		array := make([]interface{}, 0)
		err := json.Unmarshal([]byte(v), &array)

		return array, err
	case Number:
		return strconv.Atoi(v)
	}

	return nil, fmt.Errorf("invalid data type")
}
