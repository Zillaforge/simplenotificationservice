package filterpolicy

import (
	"bytes"
	"context"
	"errors"

	"github.com/open-policy-agent/opa/ast"
	"github.com/open-policy-agent/opa/rego"
	"github.com/open-policy-agent/opa/storage/inmem"
	"github.com/open-policy-agent/opa/types"
)

const RbacPackage = "data.app.rbac"

type (
	// OpenPolicy ...
	OpenPolicy struct {
		PackageName   string
		StrModule     string
		StrStor       string
		Input         map[string]interface{}
		compiler      *ast.Compiler
		r             *rego.Rego
		Builtin2Array []*Builtin2
	}
	// Builtin2 ...
	Builtin2 struct {
		Name      string
		Decl      *types.Function
		BuildFunc func(_ rego.BuiltinContext, val, exist *ast.Term) (*ast.Term, error)
	}
)

func NewRbacOpenPolicy() *OpenPolicy {
	return &OpenPolicy{
		PackageName: RbacPackage,
		StrStor:     "{}",
	}
}

func (op *OpenPolicy) compileDynModule() (err error) {
	if len(op.StrModule) <= 0 {
		err = errors.New("invalid opa module")
		return
	}
	op.compiler, err = ast.CompileModules(map[string]string{
		"opa.rego": op.StrModule,
	})
	return
}

// evalFilterPolicy evaluates this Rego object and returns a Map.
func (op *OpenPolicy) evalFilterPolicy() (result bool, err error) {

	op.setupFilterPolicy()
	op.loadBuiltin2()
	if err = op.compileDynModule(); err != nil {
		return
	}
	op.r = rego.New(rego.Query(op.PackageName),
		rego.Compiler(op.compiler),
		rego.Input(op.Input),
		rego.Store(inmem.NewFromReader(bytes.NewBufferString(op.StrStor))),
	)

	res, err := op.r.Eval(context.Background())
	if err != nil {
		return
	}
	if len(res) <= 0 {
		err = errors.New("result not found")
		return
	}
	if len(res[0].Expressions) <= 0 {
		err = errors.New("result expressions not found")
		return
	}
	// Capture key of allow : [{[map[allow:true]] map[]}]

	result = res[0].Expressions[0].Value.(map[string]interface{})["allow"].(bool)
	return
}
