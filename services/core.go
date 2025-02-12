package services

import (
	"errors"
	"fmt"
	"reflect"

	"pegasus-cloud.com/aes/toolkits/mviper"
)

type Service struct {
	Kind string
	Conn interface{}
}

const (
	_iamKind string = "iam"
)

var ServiceMap = make(map[string]*Service)

func InitServices() (err error) {
	for _, service := range mviper.Get("services").([]interface{}) {
		if service == nil {
			continue
		}
		s := interface2map(service)
		for _, key := range []string{"name", "kind"} {
			if s[key] == nil {
				return fmt.Errorf("service %s is required. it can not be empty", key)
			}
			if key == "name" {
				if reflect.TypeOf(s[key]).Kind() != reflect.String {
					return errors.New("service name is not a string type")
				}
				if ServiceMap[s["name"].(string)] != nil {
					return fmt.Errorf("service name is repeated")
				}
			}
		}
		switch s["kind"] {
		case _iamKind:
			if err := InitIAM(&IAMInput{
				Name:        s["name"].(string),
				Hosts:       s["hosts"],
				TLS:         s["tls"],
				ConnPerHost: s["connection_per_host"],
			}); err != nil {
				panic(err)
			}
		}
	}
	return nil
}

func interface2map(input interface{}) (m map[string]interface{}) {
	if m == nil {
		m = make(map[string]interface{})
	}

	val := reflect.ValueOf(input)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Map {
		for _, e := range val.MapKeys() {
			if k, ok := e.Interface().(string); ok {
				m[k] = val.MapIndex(e).Interface()
			}
		}
	}
	return
}
