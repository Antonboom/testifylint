package checkers

import (
	"go/ast"
	"go/types"
)

func xorNil(first, second ast.Expr) (ast.Expr, bool) {
	a, b := isNil(first), isNil(second)
	if xor(a, b) {
		if a {
			return second, true
		}
		return first, true
	}
	return nil, false
}

func isNil(expr ast.Expr) bool {
	return isIdentWithName("nil", expr)
}

func isNonNillableType(t types.Type) bool {
	if nil == t {
		return false
	}

	switch underlying := t.Underlying().(type) {
	case *types.Array, *types.Struct:
		return true
	case *types.Basic:
		return underlying.Info()&(types.IsBoolean|types.IsNumeric|types.IsString) != 0
	default:
		return false
	}
}
