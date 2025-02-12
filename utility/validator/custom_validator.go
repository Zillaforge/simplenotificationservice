package validator

import (
	"reflect"

	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
}

var _customValidator *validator.Validate

func init() {
	_customValidator = validator.New()
}

func (cv CustomValidator) Register(tag string, fn validator.Func) {
	_customValidator.RegisterValidation(tag, fn, true)
}

func (cv CustomValidator) NewValidateFunc(f func(v reflect.Value) (err error)) (fn validator.Func) {
	return func(fl validator.FieldLevel) bool {
		if !fl.Field().IsZero() {
			return f(fl.Field()) == nil
		}
		return true
	}
}

func Use() (validator *validator.Validate) {
	return _customValidator
}
