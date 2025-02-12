package filterpolicy

import (
	"SimpleNotificationService/utility"
	"fmt"
)

var globalFilterPolicy FilterPolicyInterface = &FilterPolicy{}

type FilterPolicyInterface interface {
	Eval(policyStr string, input map[string]interface{}) (pass bool, err error)
}

func ReplaceGlobal(instance FilterPolicyInterface) {
	globalFilterPolicy = instance
}

type FilterPolicy struct{}

//Eval ...
func (f *FilterPolicy) Eval(policyStr string, input map[string]interface{}) (pass bool, err error) {

	//user fileterpolicy value is ""
	if policyStr == "" {
		return true, nil
	}

	head := `package app.rbac
	default	allow = false
	allow`
	fPolicy, err := convertPolicy2OpaFormat("", utility.StrToBytes(policyStr))
	if err != nil {
		return false, err
	}

	//user fPolicy value is ""
	if fPolicy == "" {
		return true, nil
	}
	policy := NewRbacOpenPolicy()
	policy.StrModule = fmt.Sprintf("%s {\n%s}", head, fPolicy)
	policy.Input = input
	// TODO: may be refined
	boo, err := policy.evalFilterPolicy()
	pass = boo
	if err != nil {
		return false, err
	}
	return
}

func Eval(policyStr string, input map[string]interface{}) (pass bool, err error) {
	return globalFilterPolicy.Eval(policyStr, input)
}
