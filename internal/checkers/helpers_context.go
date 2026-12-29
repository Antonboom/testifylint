package checkers

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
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

func findSurroundingFunc(pass *analysis.Pass, cursor inspector.Cursor) *funcID {
	for fn := range cursor.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		var fType *ast.FuncType
		var fName string
		var meta funcMeta

		switch fd := fn.Node().(type) {
		case *ast.FuncDecl:
			fType, fName = fd.Type, fd.Name.Name
			meta.isSuiteTeardown = isSuiteAfterTestMethod(pass, fd)

		case *ast.FuncLit:
			fType, fName = fd.Type, "anonymous"

			parent := fn.Parent()
			if ce, ok := parent.Node().(*ast.CallExpr); ok {
				meta.isTestCleanup = isInlineTestCleanupCall(pass, ce)
				_, isGoStmt := parent.Parent().Node().(*ast.GoStmt)
				meta.isGoroutine = isGoStmt || isWaitGroupGoCall(pass, ce)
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
func (m funcMeta) isLastStatement(cursor inspector.Cursor) bool {
	for c := range cursor.Enclosing() {
		switch c.Node().(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return true
		case *ast.CaseClause, *ast.CommClause:
			// Other cases in a switch or select are alternative paths.
			continue
		case *ast.ForStmt, *ast.RangeStmt:
			// A fatal assertion in a cleanup loop can skip the remaining resources.
			if m.isTestCleanup {
				return false
			}
		}

		kind := c.ParentEdgeKind()
		if kind == edge.BlockStmt_List || kind == edge.CaseClause_Body || kind == edge.CommClause_Body {
			if next, ok := c.NextSibling(); ok {
				return isSimpleReturn(next.Node())
			}
		}
	}
	return false
}

func isSimpleReturn(stmt ast.Node) bool {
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
