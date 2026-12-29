package checkers

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

func isInlineTestCleanupCall(pass *analysis.Pass, ce *ast.CallExpr) bool {
	if len(ce.Args) != 1 {
		return false
	}
	if _, ok := ce.Args[0].(*ast.FuncLit); !ok {
		return false
	}
	// Callee also resolves Cleanup on the testing.TB interface and type parameters.
	fn, ok := typeutil.Callee(pass.TypesInfo, ce).(*types.Func)
	return ok && fn.Name() == "Cleanup" && fn.Pkg() != nil && fn.Pkg().Path() == "testing"
}

func isSubTestRun(pass *analysis.Pass, ce *ast.CallExpr) bool {
	se, ok := ast.Unparen(ce.Fun).(*ast.SelectorExpr)
	if !ok || se.Sel == nil {
		return false
	}
	return (implementsTestingT(pass, se.X) || implementsTestifySuite(pass, se.X)) && se.Sel.Name == "Run"
}

func isTestingFuncOrMethod(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	return hasTestingTParam(pass, fd.Type) || isSuiteMethod(pass, fd)
}

func isTestingAnonymousFunc(pass *analysis.Pass, ft *ast.FuncType) bool {
	return hasTestingTParam(pass, ft)
}

func hasTestingTParam(pass *analysis.Pass, ft *ast.FuncType) bool {
	if ft == nil || ft.Params == nil {
		return false
	}

	for _, param := range ft.Params.List {
		if implementsTestingT(pass, param.Type) {
			return true
		}
	}
	return false
}
