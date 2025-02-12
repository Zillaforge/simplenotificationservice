package handler

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
)

const customSNSTag string = "sns"

func appendTagVal(field reflect.Type, reg []string, output *[]string) {
	switch field.Kind() {
	case reflect.Slice:
		elem := field.Elem()
		for j := 0; j < elem.NumField(); j++ {
			childReg := reg
			childReg = append(childReg, "%d")
			if elem.Field(j).Tag.Get(customSNSTag) != "" {
				childReg = append(childReg, elem.Field(j).Tag.Get(customSNSTag))
			}
			appendTagVal(elem.Field(j).Type, childReg, output)
		}
	case reflect.Struct, reflect.String, reflect.Int:
		*output = append(*output, strings.Join(reg, "."))
	}
}

func (QueryBindingHandler) SNSQueryArray(req *http.Request, obj interface{}) (err error) {
	type reg struct {
		key        string
		roleGroups [][]string
	}
	v := reflect.ValueOf(obj).Elem()
	t := reflect.TypeOf(obj).Elem()
	regs := []reg{}
	for i := 0; i < v.NumField(); i++ {
		reg := reg{
			key: t.Field(i).Name,
		}
		for _, r := range strings.Split(t.Field(i).Tag.Get(customSNSTag), ",") {
			rule := []string{r}
			output := []string{}
			appendTagVal(v.Field(i).Type(), rule, &output)
			reg.roleGroups = append(reg.roleGroups, output)
		}
		regs = append(regs, reg)
	}
	for i := 1; i <= len(req.URL.Query()); i++ {
		for _, reg := range regs {
			for _, rg := range reg.roleGroups {
				vals := []string{}
				for _, rule := range rg {
					if req.URL.Query().Get(fmt.Sprintf(rule, i)) != "" {
						vals = append(vals, req.URL.Query().Get(fmt.Sprintf(rule, i)))
					}
				}
				if len(vals) == len(rg) {
					reflect.ValueOf(obj).MethodByName(strings.Join([]string{reg.key, "Handler"}, "")).Call([]reflect.Value{
						reflect.ValueOf(vals),
					})
				}
			}
		}
	}
	return nil
}
