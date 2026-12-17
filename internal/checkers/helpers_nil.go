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

func isNillableType(t types.Type) bool {
	switch t.(type) {
	case nil, *types.Tuple:
		// There is no single argument type to check.
		return true
	}

	return types.AssignableTo(types.Typ[types.UntypedNil], t.Underlying())
}
