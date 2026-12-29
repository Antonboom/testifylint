package checkers

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
)

type funcID struct {
	pos    token.Pos
	posStr string
	name   string
	meta   funcMeta
}

type funcMeta struct {
	isTestCleanup   bool
	isSuiteTeardown bool
	isGoroutine     bool
	isHTTPHandler   bool
}

func (id funcID) String() string {
	return fmt.Sprintf("%s at %s", id.name, id.posStr)
}

func findSurroundingFunc(pass *analysis.Pass, stack []ast.Node) *funcID {
	for i := len(stack) - 2; i >= 0; i-- {
		var fType *ast.FuncType
		var fName string
		var meta funcMeta

		switch fd := stack[i].(type) {
		case *ast.FuncDecl:
			fType, fName = fd.Type, fd.Name.Name
			meta.isSuiteTeardown = isSuiteAfterTestMethod(pass, fd)

		case *ast.FuncLit:
			fType, fName = fd.Type, "anonymous"

			if i >= 2 {
				if ce, ok := stack[i-1].(*ast.CallExpr); ok {
					meta.isTestCleanup = isInlineTestCleanupCall(pass, ce)
					_, goStmt := stack[i-2].(*ast.GoStmt)
					meta.isGoroutine = goStmt || isWaitGroupGoCall(pass, ce)
				}
			}

		default:
			continue
		}

		meta.isHTTPHandler = mimicHTTPHandler(pass, fType)
		return &funcID{
			pos:    fType.Pos(),
			posStr: pass.Fset.Position(fType.Pos()).String(),
			name:   fName,
			meta:   meta,
		}
	}
	return nil
}

// isLastStatement checks the enclosing blocks up to the nearest function.
// A return that only passes values back also ends the current path.
func (m funcMeta) isLastStatement(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		var stmts []ast.Stmt
		switch n := stack[i].(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return true
		case *ast.ForStmt, *ast.RangeStmt:
			// A fatal assertion in a cleanup loop can skip the remaining resources.
			if m.isTestCleanup {
				return false
			}
			continue
		case *ast.BlockStmt:
			// Other cases in a switch or select are alternative paths.
			switch stack[i+1].(type) {
			case *ast.CaseClause, *ast.CommClause:
				continue
			}
			stmts = n.List
		case *ast.CaseClause:
			stmts = n.Body
		case *ast.CommClause:
			stmts = n.Body
		default:
			continue
		}

		last := len(stmts) - 1
		if len(stmts) == 0 || stmts[last] == stack[i+1] {
			continue
		}
		return last > 0 && stmts[last-1] == stack[i+1] && isSimpleReturn(stmts[last])
	}
	return false
}

func isSimpleReturn(stmt ast.Stmt) bool {
	ret, ok := stmt.(*ast.ReturnStmt)
	if !ok {
		return false
	}
	for _, result := range ret.Results {
		switch result.(type) {
		case *ast.Ident, *ast.BasicLit, *ast.FuncLit:
		default:
			return false
		}
	}
	return true
}

func findNearestNode[T ast.Node](stack []ast.Node) (v T) {
	v, _ = findNearestNodeWithIdx[T](stack)
	return
}

func findNearestNodeWithIdx[T ast.Node](stack []ast.Node) (v T, index int) {
	for i := len(stack) - 2; i >= 0; i-- {
		if n, ok := stack[i].(T); ok {
			return n, i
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
