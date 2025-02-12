package binding

import (
	"net/http"
	"reflect"
	"strconv"

	"github.com/go-playground/validator/v10"
)

type QueryBinding struct {
	validate *validator.Validate
	handlers []func(req *http.Request, obj interface{}) error
}

func New() QueryBinding {
	b := QueryBinding{
		validate: validator.New(),
	}
	b.validate.SetTagName("binding")
	return b
}

func (QueryBinding) Name() string {
	return "query"
}

func (jb QueryBinding) Bind(req *http.Request, obj interface{}) error {
	v := reflect.ValueOf(obj).Elem()
	t := reflect.TypeOf(obj).Elem()
	for i := 0; i < v.NumField(); i++ {
		if t.Field(i).Tag.Get("form") != "" {
			var val interface{}
			switch v.Field(i).Kind() {
			case reflect.Int:
				val, _ = strconv.Atoi(req.URL.Query().Get(t.Field(i).Tag.Get("form")))
			case reflect.String:
				val = req.URL.Query().Get(t.Field(i).Tag.Get("form"))
			}
			v.Field(i).Set(reflect.ValueOf(val))
		}
	}
	for _, h := range jb.handlers {
		h(req, obj)
	}
	return jb.validate.Struct(obj)
}

func (jb *QueryBinding) AddHandler(f func(req *http.Request, obj interface{}) (err error)) {
	jb.handlers = append(jb.handlers, f)
}
