package filterpolicy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var (
	policy bytes.Buffer
)

//convertPolicy2OpaFormat convert the filter to opa format and return the opa format string
func convertPolicy2OpaFormat(key string, data []byte) (string, error) {
	if key == "" {
		policy.Reset()
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("json unmarshal failed: %v", err)
	}
	if len(result) > 5 {
		return "", errors.New("convert error: can not have more than 5 key-value pairs")
	}
	for i, d := range result {
		switch {
		case i == "anything-but" && key != "":
			result, err := GenAnyBut(key, reflect.ValueOf(d))
			if err != nil {
				return "", err
			}
			policy.WriteString(result + "\n")
		case i == "prefix" && key != "":
			result, err := GenPrefix(key, reflect.ValueOf(d))
			if err != nil {
				return "", err
			}
			policy.WriteString(result + "\n")
		case i == "numeric" && key != "":
			if reflect.ValueOf(d).Len() != 2 && reflect.ValueOf(d).Len() != 4 {
				return "", fmt.Errorf("convert error: the numeric length error with key:%s", key)
			}
			result, err := GenNumeric(key, reflect.ValueOf(d))
			if err != nil {
				return "", err
			}
			policy.WriteString(result + "\n")
		case i == "exists" && key != "":
			if _, ok := reflect.ValueOf(d).Interface().(bool); ok {
				policy.WriteString(fmt.Sprintf(`exists("%s",%v)`, key, d) + "\n")
			} else {
				return "", fmt.Errorf("convert error: the exists value must be boolean with key:%s", key)
			}
		default:
			if key != "" {
				return "", fmt.Errorf("convert error: the keyword %s not support with key:%s", i, key)
			}
			switch reflect.TypeOf(d).Kind() {
			case reflect.Slice:
				s := reflect.ValueOf(d)
				if _, ok := reflect.Value(s.Index(0)).Interface().(string); ok {
					result, err := GenAnyContains(i, d)
					if err != nil {
						return "", err
					}
					policy.WriteString(result + "\n")
				} else if _, ok := reflect.Value(s.Index(0)).Interface().(map[string]interface{}); ok {
					b, _ := json.Marshal(reflect.Value(s.Index(0)).Interface().(map[string]interface{}))
					if _, err := convertPolicy2OpaFormat(i, b); err != nil {
						return "", err
					}
				}
			default:
				return "", fmt.Errorf("convert error: the key:%s value must be array", i)
			}
		}
	}

	return policy.String(), nil
}

//GenAnyContains generate the opa anything_contains buildfunc format and return the opa buildfunc format string
func GenAnyContains(key string, arr interface{}) (string, error) {
	data, err := json.Marshal(arr)
	if err != nil {
		return "", fmt.Errorf("convert error: the anything-contains marshal error with key:%s", key)
	}
	return fmt.Sprintf("anything_contains(input.%s,%s)", key, string(data)), err
}

//GenAnyBut generate the opa anything_but buildfunc format and return the opa buildfunc format string
func GenAnyBut(key string, arr reflect.Value) (string, error) {
	var con []string

	switch reflect.Value(arr).Kind() {
	default:
		return "", fmt.Errorf("convert error: the anything-but value must be string with key:%s", key)
	case reflect.String:
		return fmt.Sprintf(`anything_but(input.%s,"%s")`, key, reflect.Value(arr).String()), nil
	case reflect.Slice:
		for i := 0; i < arr.Len(); i++ {
			if data, ok := reflect.Value(arr.Index(i)).Interface().(string); ok {
				con = append(con, data)
			} else {
				return "", fmt.Errorf("convert error: the anything-but value must be string array with key:%s", key)
			}
		}
		result := strings.Replace(fmt.Sprintf("%q", con), " ", ",", -1)
		return fmt.Sprintf("anything_but(input.%s,%s)", key, result), nil
	}
}

//GenNumeric generate the opa numeric buildfunc format and return the opa buildfunc format string
func GenNumeric(key string, arr reflect.Value) (string, error) {
	var con []interface{}

	for i := 0; i < arr.Len(); i++ {
		if data, ok := reflect.Value(arr.Index(i)).Interface().(string); ok {
			if arr.Len() == 4 && data == "=" {
				return "", fmt.Errorf("convert error: the range of numeric value is invalid with key:%s", key)
			}
			if i%2 != 0 {
				return "", fmt.Errorf("convert error: the numeric value %s must be a number with key:%s", data, key)
			}
			if data != "=" && data != "<" && data != ">" && data != "<=" && data != ">=" {
				return "", fmt.Errorf(`convert error: the numeric value "%v" must be "= , < , > , <= , >=" with key:%s`, data, key)
			}
			con = append(con, `"`+data+`"`)
		} else if data, ok := reflect.Value(arr.Index(i)).Interface().(float64); ok {
			if i%2 == 0 {
				return "", fmt.Errorf(`convert error: the numeric value "%v" must be "= , < , > , <= , >=" with key:%s`, data, key)
			}
			con = append(con, data)
		} else {
			return "", fmt.Errorf("convert error: the numeric value format error with key:%s", key)
		}
	}

	//check the numeric range is correct
	if arr.Len() == 4 {
		//the compare value can't equal
		if reflect.Value(arr.Index(1)).Interface().(float64) == reflect.Value(arr.Index(3)).Interface().(float64) {
			return "", fmt.Errorf("convert error: the range of numeric value is invalid with key:%s", key)
		}

		target := (reflect.Value(arr.Index(1)).Interface().(float64) + reflect.Value(arr.Index(3)).Interface().(float64)) / 2
		for i := 0; i < arr.Len(); i += 2 {
			if boo, err := checkNumeric(target, reflect.Value(arr.Index(i+1)).Interface().(float64), reflect.Value(arr.Index(i)).Interface().(string)); err != nil {
				return "", err
			} else if !boo {
				return "", fmt.Errorf("convert error: the range of numeric value is invalid with key:%s", key)
			}
		}
	}
	result := strings.Replace(fmt.Sprintf("%v", con), " ", ",", -1)
	return fmt.Sprintf("numeric(input.%s,%s)", key, result), nil
}

//GenPrefix generate the opa prefix buildfunc format and return the opa buildfunc format string
func GenPrefix(key string, arr reflect.Value) (string, error) {
	if _, ok := reflect.Value(arr).Interface().(string); ok {
		return fmt.Sprintf(`prefix(input.%s,"%s")`, key, reflect.Value(arr).Interface().(string)), nil
	}
	return "", fmt.Errorf("convert error: the prefix value must be string with key:%s", key)
}

func checkNumeric(target, val float64, op string) (bool, error) {
	switch {
	case op == "<":
		if target < val {
			return true, nil
		}
	case op == ">":
		if target > val {
			return true, nil
		}
	case op == "<=":
		if target <= val {
			return true, nil
		}
	case op == ">=":
		if target >= val {
			return true, nil
		}
	}
	return false, nil
}
