package filterpolicy

import (
	"errors"
	"strings"

	"github.com/open-policy-agent/opa/ast"
	"github.com/open-policy-agent/opa/rego"
	"github.com/open-policy-agent/opa/types"
)

// load all Builtin2 function
func (op *OpenPolicy) loadBuiltin2() {
	for _, build2 := range op.Builtin2Array {
		ast.RegisterBuiltin(&ast.Builtin{Name: build2.Name, Decl: build2.Decl})
		rego.RegisterBuiltin2(&rego.Function{Name: build2.Name, Decl: build2.Decl}, build2.BuildFunc)
	}
}

func (op *OpenPolicy) setupFilterPolicy() {
	op.Builtin2Array = append(op.Builtin2Array, []*Builtin2{
		{
			Name: "anything_but",
			Decl: types.NewFunction(types.Args(types.S, types.A), types.B),
			BuildFunc: func(_ rego.BuiltinContext, val, arr *ast.Term) (*ast.Term, error) {
				src := convert2StrArray(val)
				tgt := convert2StrArray(arr)
				for _, s := range src {
					for _, t := range tgt {
						if s == t {
							return ast.BooleanTerm(false), nil
						}
					}
				}
				return ast.BooleanTerm(true), nil
			},
		},
		{
			Name: "anything_contains",
			Decl: types.NewFunction(types.Args(types.A, types.A), types.B),
			BuildFunc: func(_ rego.BuiltinContext, Val, Ctn *ast.Term) (*ast.Term, error) {
				src := convert2StrArray(Val)
				tgt := convert2StrArray(Ctn)
				for _, s := range src {
					for _, t := range tgt {
						if s == t {
							return ast.BooleanTerm(true), nil
						}
					}
				}
				return ast.BooleanTerm(false), nil
			},
		},
		{
			Name: "exists",
			Decl: types.NewFunction(types.Args(types.S, types.B), types.B),
			BuildFunc: func(_ rego.BuiltinContext, val, exist *ast.Term) (*ast.Term, error) {
				if tgtStr, ok := val.Value.(ast.String); ok {
					for k := range op.Input {
						if k == string(tgtStr) {
							return exist, nil
						}
					}
				}
				if b, ok := exist.Value.(ast.Boolean); ok {
					return ast.BooleanTerm(!bool(b)), nil
				}
				return nil, errors.New("not exist")
			},
		},
		{
			Name: "prefix",
			Decl: types.NewFunction(types.Args(types.A, types.A), types.B),
			BuildFunc: func(_ rego.BuiltinContext, Val, Ctn *ast.Term) (*ast.Term, error) {
				arr := convert2StrArray(Ctn)
				for _, d := range arr {
					if tgtStr, ok := Val.Value.(ast.String); ok {
						if boo := strings.HasPrefix(string(tgtStr), string(d)); boo {
							return ast.BooleanTerm(true), nil
						}
					}
				}
				return ast.BooleanTerm(false), nil
			},
		},
		{
			Name: "numeric",
			Decl: types.NewFunction(types.Args(types.A, types.A), types.B),
			BuildFunc: func(_ rego.BuiltinContext, Val, Ctn *ast.Term) (*ast.Term, error) {

				arr := Ctn.Value.(*ast.Array)

				if arr.Len() != 2 && arr.Len() != 4 {
					return ast.BooleanTerm(false), errors.New("numeric length error")
				}
				for i := 0; i < arr.Len(); i += 2 {
					if boo, err := compareNumber(arr.Elem(i+1).Value, Val.Value, arr.Elem(i).Value.(ast.String)); err != nil {
						return nil, err
					} else if !boo {
						return ast.BooleanTerm(false), nil
					}
				}
				return ast.BooleanTerm(true), nil
			},
		},
	}...)
}

func convert2StrArray(v *ast.Term) []ast.String {
	var tgtArr []ast.String
	if str, ok := v.Value.(ast.String); ok {
		tgtArr = append(tgtArr, str)
	}

	if arr, ok := v.Value.(*ast.Array); ok {
		arr.Foreach(func(t *ast.Term) {
			if str, ok := t.Value.(ast.String); ok {
				tgtArr = append(tgtArr, str)
			}
		})
	}
	return tgtArr
}

func compareNumber(val, pri ast.Value, op ast.String) (bool, error) {
	switch {
	case op == "=":
		if pri.Compare(val) == 0 {
			return true, nil
		}
		return false, nil
	case op == "<":
		if pri.Compare(val) < 0 {
			return true, nil
		}
		return false, nil
	case op == ">":
		if pri.Compare(val) > 0 {
			return true, nil
		}
		return false, nil
	case op == "<=":
		if pri.Compare(val) <= 0 {
			return true, nil
		}
		return false, nil
	case op == ">=":
		if pri.Compare(val) >= 0 {
			return true, nil
		}
		return false, nil
	default:
		return false, errors.New(`the colunm must be "< , > , <= , >="`)
	}
}
