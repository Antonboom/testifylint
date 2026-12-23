package checkers

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

type funcID struct {
	pos    token.Pos
	posStr string
	name   string
	meta   funcMeta
}

type funcMeta struct {
	isTestCleanup bool
	isGoroutine   bool
	isHTTPHandler bool
}

func (id funcID) String() string {
	return fmt.Sprintf("%s at %s", id.name, id.posStr)
}

func findSurroundingFunc(pass *analysis.Pass, cursor inspector.Cursor) *funcID {
	for fn := range cursor.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		var fType *ast.FuncType
		var fName string
		var isTestCleanup bool
		var isGoroutine bool
		var isHTTPHandler bool

		switch fd := fn.Node().(type) {
		case *ast.FuncDecl:
			fType, fName = fd.Type, fd.Name.Name

			if isSuiteMethod(pass, fd) {
				if ident := fd.Name; ident != nil && isSuiteAfterTestMethod(ident.Name) {
					isTestCleanup = true
				}
			}

			if mimicHTTPHandler(pass, fd.Type) {
				isHTTPHandler = true
			}

		case *ast.FuncLit:
			fType, fName = fd.Type, "anonymous"

			if mimicHTTPHandler(pass, fType) {
				isHTTPHandler = true
			}

			parent := fn.Parent()
			if ce, ok := parent.Node().(*ast.CallExpr); ok {
				if se, ok := ce.Fun.(*ast.SelectorExpr); ok {
					isTestCleanup = implementsTestingT(pass, se.X) && se.Sel != nil && (se.Sel.Name == "Cleanup")
				}

				_, isGoStmt := parent.Parent().Node().(*ast.GoStmt)
				isGoroutine = isGoStmt || isWaitGroupGoCall(pass, ce)
			}

		default:
			continue
		}

		return &funcID{
			pos:    fType.Pos(),
			posStr: pass.Fset.Position(fType.Pos()).String(),
			name:   fName,
			meta: funcMeta{
				isTestCleanup: isTestCleanup,
				isGoroutine:   isGoroutine,
				isHTTPHandler: isHTTPHandler,
			},
		}
	}
	return nil
}

func findNearestNode[T ast.Node](cursor inspector.Cursor) (v T) {
	for ancestor := range cursor.Enclosing(v) {
		if ancestor != cursor {
			return ancestor.Node().(T)
		}
	}
	return
}

func fnContainsAssertions(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Body == nil {
		return false
	}

	for _, s := range fn.Body.List {
		if isAssertionStmt(pass, s) {
			return true
		}
	}
	return false
}

func isAssertionStmt(pass *analysis.Pass, stmt ast.Stmt) bool {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}

	ce, ok := expr.X.(*ast.CallExpr)
	if !ok {
		return false
	}

	return NewCallMeta(pass, ce) != nil
}
