package checkers

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// ElementsMatch detects situations like
//
//	slices.Sort(a)
//	slices.Sort(b)
//	assert.True(t, slices.Equal(a, b))
//
// and suggests
//
//	assert.ElementsMatch(t, a, b)
type ElementsMatch struct{}

// NewElementsMatch constructs ElementsMatch checker.
func NewElementsMatch() ElementsMatch { return ElementsMatch{} }
func (ElementsMatch) Name() string    { return "elements-match" }

func (checker ElementsMatch) Check(pass *analysis.Pass, insp *inspector.Inspector) (diags []analysis.Diagnostic) {
	insp.Preorder([]ast.Node{(*ast.BlockStmt)(nil)}, func(node ast.Node) {
		stmts := node.(*ast.BlockStmt).List
		for i := 2; i < len(stmts); i++ {
			if d := checker.checkSortedSlices(pass, stmts[i-2], stmts[i-1], stmts[i]); d != nil {
				diags = append(diags, *d)
			}
		}
	})
	return diags
}

func (checker ElementsMatch) checkSortedSlices(pass *analysis.Pass, first, second, assertion ast.Stmt) *analysis.Diagnostic {
	a := sortedSlice(pass, first)
	b := sortedSlice(pass, second)
	if a == nil || b == nil || a == b {
		return nil
	}

	stmt, ok := assertion.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	ce, ok := stmt.X.(*ast.CallExpr)
	if !ok {
		return nil
	}
	call := NewCallMeta(pass, ce)
	if call == nil || call.Fn.NameFTrimmed != "True" || len(call.Args) == 0 {
		return nil
	}

	args := slicesCallArgs(pass, call.Args[0], "Equal")
	if len(args) != 2 {
		return nil
	}
	x, y := sliceVariable(pass, args[0]), sliceVariable(pass, args[1])
	if (a != x || b != y) && (a != y || b != x) {
		return nil
	}

	fn := "ElementsMatch"
	if call.Fn.IsFmt {
		fn += "f"
	}
	msg := fmt.Sprintf("consider %s.%s for order-independent comparison", call.SelectorXStr, fn)
	return newDiagnostic(checker.Name(), call, msg)
}

func sortedSlice(pass *analysis.Pass, stmt ast.Stmt) *types.Var {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	args := slicesCallArgs(pass, expr.X, "Sort")
	if len(args) != 1 {
		return nil
	}
	return sliceVariable(pass, args[0])
}

func sliceVariable(pass *analysis.Pass, expr ast.Expr) *types.Var {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := pass.TypesInfo.ObjectOf(id).(*types.Var)
	return v
}

func slicesCallArgs(pass *analysis.Pass, expr ast.Expr, name string) []ast.Expr {
	ce, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, ce).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "slices" || fn.Name() != name {
		return nil
	}
	return ce.Args
}
