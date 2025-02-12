package converter

import (
	"errors"
	"reflect"
)

func ConvertAttributes(a interface{}, v interface{}) (err error) {

	attrs := reflect.Indirect(reflect.ValueOf(v))

	switch reflect.TypeOf(a).Kind() {
	case reflect.Slice:
		va := reflect.ValueOf(a)
		for i := 0; i < va.Len(); i++ {
			kv := va.Index(i)
			f := attrs.FieldByName(kv.Field(0).String())
			if f.IsValid() {
				switch f.Kind() {
				case reflect.String:
					f.SetString(kv.Field(1).String())
				case reflect.Ptr:
					f.Set(kv.Field(1).Addr())
				}
			}
		}
	default:
		return errors.New("a is invalid")
	}

	return
}
