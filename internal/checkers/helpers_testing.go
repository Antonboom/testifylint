package checkers

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

func isSubTestRun(pass *analysis.Pass, ce *ast.CallExpr) bool {
	se, ok := ce.Fun.(*ast.SelectorExpr)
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

// isStdTestFunc identifies top-level Go tests with the signature func(*testing.T).
func isStdTestFunc(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	if fd.Recv != nil || fd.Body == nil || fd.Type.Params.NumFields() != 1 ||
		fd.Type.Results.NumFields() != 0 || fd.Type.TypeParams.NumFields() != 0 {
		return false
	}
	return isStdTestName(fd.Name.Name) &&
		strings.HasSuffix(pass.Fset.PositionFor(fd.Pos(), false).Filename, "_test.go") &&
		isStdTestingTType(pass, fd.Type.Params.List[0].Type)
}

func isStdTestName(name string) bool {
	suffix, ok := strings.CutPrefix(name, "Test")
	first, _ := utf8.DecodeRuneInString(suffix)
	return ok && !unicode.IsLower(first)
}

func isExternalTestPackage(pass *analysis.Pass) bool {
	if !strings.HasSuffix(pass.Pkg.Name(), "_test") || !strings.HasSuffix(pass.Pkg.Path(), "_test") {
		return false
	}
	// An ordinary package may also have a name and import path ending in "_test".
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(file.FileStart).Name(), "_test.go") {
			return false
		}
	}
	return true
}

// isStdTestingTType reports whether the expression has type *testing.T from the standard library.
func isStdTestingTType(pass *analysis.Pass, expr ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return false
	}
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == "T"
}
