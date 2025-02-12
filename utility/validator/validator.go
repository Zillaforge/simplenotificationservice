package validator

import (
	"fmt"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Init customize validator
func init() {
	if _, ok := binding.Validator.Engine().(*validator.Validate); ok {

	} else {
		fmt.Println("Validator Register FAILED.")
	}

}

// Validate for checking content follow field rule.
func Validate(obj interface{}) error {
	return binding.Validator.ValidateStruct(obj)
}

// Var validates a single variable using tag style validation.
// eg.
// var i int
// validate.Var(i, "gt=1,lt=10")
func Var(field interface{}, tag string) error {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		return v.Var(field, tag)
	}
	return fmt.Errorf("Failed to validate")
}

var oneofValsCache = map[string][]string{}
var oneofValsCacheRWLock = sync.RWMutex{}

func parseOneOfParam2(s string) []string {

	oneofValsCacheRWLock.RLock()
	vals, ok := oneofValsCache[s]
	oneofValsCacheRWLock.RUnlock()
	if !ok {
		oneofValsCacheRWLock.Lock()
		vals = strings.Fields(s)
		oneofValsCache[s] = vals
		oneofValsCacheRWLock.Unlock()
	}
	return vals
}
