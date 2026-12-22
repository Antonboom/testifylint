package checkers

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/Antonboom/testifylint/internal/analysisutil"
)

// WrongT detects assertions using an invalid testing.T or an assertion object
// bound to a parent test inside a subtest.
//
//	assert.Equal(nil, expected, actual)
//	assert.Equal(&testing.T{}, expected, actual)
//
//	a := assert.New(t)
//	t.Run("sub", func(t *testing.T) {
//		a.Equal(expected, actual)
//	})
type WrongT struct{}

// NewWrongT constructs WrongT checker.
func NewWrongT() *WrongT    { return new(WrongT) }
func (WrongT) Name() string { return "wrong-t" }

const (
	wrongTNilReport   = "do not pass nil as testing.T"
	wrongTFreshReport = "do not pass freshly created testing.T"
)

func (checker WrongT) Check(pass *analysis.Pass, insp *inspector.Inspector) (diagnostics []analysis.Diagnostic) {
	bindings := collectWrongTBindings(pass, insp)

	insp.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(node ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return false
		}

		call := node.(*ast.CallExpr)
		fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		if !ok || !isAssertOrRequirePkg(fn.Pkg()) {
			return true
		}

		if msg := wrongTCallReport(pass, bindings, call, fn, stack); msg != "" {
			diagnostics = append(diagnostics, *newDiagnostic(checker.Name(), call, msg))
		}
		return true
	})

	return diagnostics
}

func wrongTCallReport(pass *analysis.Pass, bindings wrongTBindings, call *ast.CallExpr, fn *types.Func, stack []ast.Node) string {
	sig := fn.Signature()
	if sig.Recv() == nil {
		if len(call.Args) == 0 || !hasTestifyTestingTFirstParam(sig) {
			return ""
		}
		switch bindings.valueOf(pass, call.Args[0], nil).kind {
		case wrongTNil:
			return wrongTNilReport
		case wrongTFresh:
			return wrongTFreshReport
		case wrongTUnknown, wrongTParameter, wrongTAssertion:
			return ""
		}
		return ""
	}

	if !isTestifyAssertionsType(sig.Recv().Type()) {
		return ""
	}
	se, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || pass.TypesInfo.Selections[se] == nil || pass.TypesInfo.Selections[se].Kind() != types.MethodVal {
		return ""
	}
	value := bindings.valueOf(pass, se.X, nil)
	if value.kind == wrongTAssertion && usesParentTestingT(pass, stack, value.test) {
		return fmt.Sprintf("assertion object %s was created with outer scope's testing.T", analysisutil.NodeString(pass.Fset, se.X))
	}
	return ""
}

// usesParentTestingT checks the immediate t.Run callback and its enclosing
// function parameters by object identity, regardless of the parameters' names.
func usesParentTestingT(pass *analysis.Pass, stack []ast.Node, obj *types.Var) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		switch fn := stack[i].(type) {
		case *ast.FuncDecl:
			return false
		case *ast.FuncLit:
			return isTestingTRunCallback(pass, stack[:i], fn) && isEnclosingParameter(pass, stack[:i], obj)
		}
	}
	return false
}

func isEnclosingParameter(pass *analysis.Pass, stack []ast.Node, obj *types.Var) bool {
	for _, ancestor := range stack {
		var ft *ast.FuncType
		switch f := ancestor.(type) {
		case *ast.FuncDecl:
			ft = f.Type
		case *ast.FuncLit:
			ft = f.Type
		}
		if ft == nil || ft.Params == nil {
			continue
		}
		for _, field := range ft.Params.List {
			for _, name := range field.Names {
				if pass.TypesInfo.Defs[name] == obj {
					return true
				}
			}
		}
	}
	return false
}

func isTestingTRunCallback(pass *analysis.Pass, stack []ast.Node, callback *ast.FuncLit) bool {
	for _, s := range slices.Backward(stack) {
		if _, ok := s.(*ast.ParenExpr); ok {
			continue
		}
		call, ok := s.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 || ast.Unparen(call.Args[1]) != callback {
			return false
		}
		fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		return ok && fn.Name() == "Run" && fn.Signature().Recv() != nil && isTestingTPointer(fn.Signature().Recv().Type())
	}
	return false
}

type wrongTKind uint8

const (
	wrongTUnknown wrongTKind = iota
	wrongTNil
	wrongTFresh
	wrongTParameter
	wrongTAssertion
)

type wrongTValue struct {
	kind wrongTKind
	test *types.Var
}

type wrongTBinding struct {
	declared bool
	unknown  bool
	zero     bool
	values   []ast.Expr
}

type wrongTBindings map[*types.Var]*wrongTBinding

// Track local values without guessing execution order. Multiple assignments
// are usable only if they all prove the same origin. Taking the variable's
// address or assigning an unknown value invalidates that proof.
func collectWrongTBindings(pass *analysis.Pass, insp *inspector.Inspector) wrongTBindings {
	bindings := make(wrongTBindings)

	nodes := []ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil), (*ast.UnaryExpr)(nil)}
	insp.Preorder(nodes, func(node ast.Node) {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				id, _ := ast.Unparen(lhs).(*ast.Ident)
				if len(n.Lhs) == len(n.Rhs) {
					bindings.record(pass, id, n.Rhs[i], false)
				} else {
					bindings.record(pass, id, nil, false)
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if len(n.Names) == len(n.Values) {
					bindings.record(pass, name, n.Values[i], false)
				} else {
					bindings.record(pass, name, nil, len(n.Values) == 0)
				}
			}
		case *ast.RangeStmt:
			for _, lhs := range []ast.Expr{n.Key, n.Value} {
				id, _ := ast.Unparen(lhs).(*ast.Ident)
				bindings.record(pass, id, nil, false)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				id, _ := ast.Unparen(n.X).(*ast.Ident)
				bindings.record(pass, id, nil, false)
			}
		}
	})
	return bindings
}

func (bindings wrongTBindings) record(pass *analysis.Pass, id *ast.Ident, value ast.Expr, zero bool) {
	if id == nil || id.Name == "_" {
		return
	}
	obj, ok := pass.TypesInfo.ObjectOf(id).(*types.Var)
	if !ok || obj.Parent() == pass.Pkg.Scope() {
		return
	}
	typ := obj.Type()
	if !isTestingTPointer(typ) && !isTestifyTestingTType(typ) && !isTestifyAssertionsType(typ) {
		return
	}
	b := bindings[obj]
	if b == nil {
		b = new(wrongTBinding)
		bindings[obj] = b
	}
	b.declared = b.declared || pass.TypesInfo.Defs[id] != nil
	switch {
	case value != nil:
		b.values = append(b.values, value)
	case zero && (isTestingTPointer(typ) || isTestifyTestingTType(typ)):
		b.zero = true
	default:
		b.unknown = true
	}
}

func (bindings wrongTBindings) valueOf(pass *analysis.Pass, expr ast.Expr, visiting map[*types.Var]bool) wrongTValue {
	expr = ast.Unparen(expr)
	if analysisutil.IsObj(pass.TypesInfo, expr, types.Universe.Lookup("nil")) {
		return wrongTValue{kind: wrongTNil}
	}

	switch e := expr.(type) {
	case *ast.Ident:
		if obj, ok := pass.TypesInfo.ObjectOf(e).(*types.Var); ok {
			return bindings.variableValue(pass, obj, visiting)
		}
	case *ast.UnaryExpr:
		if e.Op == token.AND && isTestingTPointer(pass.TypesInfo.TypeOf(e)) {
			if _, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok {
				return wrongTValue{kind: wrongTFresh}
			}
		}
	case *ast.CallExpr:
		return bindings.callValue(pass, e, visiting)
	}
	return wrongTValue{}
}

func (bindings wrongTBindings) variableValue(pass *analysis.Pass, obj *types.Var, visiting map[*types.Var]bool) wrongTValue {
	b := bindings[obj]
	if b == nil {
		if isTestingTPointer(obj.Type()) {
			return wrongTValue{kind: wrongTParameter, test: obj}
		}
		return wrongTValue{}
	}
	if !b.declared || b.unknown || visiting[obj] {
		return wrongTValue{}
	}
	if visiting == nil {
		visiting = make(map[*types.Var]bool)
	}
	visiting[obj] = true
	defer delete(visiting, obj)

	var result wrongTValue
	if b.zero {
		result.kind = wrongTNil
	}
	for _, expr := range b.values {
		value := bindings.valueOf(pass, expr, visiting)
		if value.kind == wrongTUnknown || (result.kind != wrongTUnknown && result != value) {
			return wrongTValue{}
		}
		result = value
	}
	return result
}

func (bindings wrongTBindings) callValue(pass *analysis.Pass, call *ast.CallExpr, visiting map[*types.Var]bool) wrongTValue {
	if len(call.Args) != 1 {
		return wrongTValue{}
	}
	if isTestingTPointer(pass.TypesInfo.TypeOf(call)) {
		if analysisutil.IsObj(pass.TypesInfo, ast.Unparen(call.Fun), types.Universe.Lookup("new")) &&
			pass.TypesInfo.Types[call.Args[0]].IsType() {
			return wrongTValue{kind: wrongTFresh}
		}
		if pass.TypesInfo.Types[call.Fun].IsType() &&
			analysisutil.IsObj(pass.TypesInfo, ast.Unparen(call.Args[0]), types.Universe.Lookup("nil")) {
			return wrongTValue{kind: wrongTNil}
		}
	}
	if isTestifyTestingTType(pass.TypesInfo.TypeOf(call)) && pass.TypesInfo.Types[call.Fun].IsType() {
		return bindings.valueOf(pass, call.Args[0], visiting)
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if ok && fn.Name() == "New" && fn.Signature().Recv() == nil && isAssertOrRequirePkg(fn.Pkg()) {
		if value := bindings.valueOf(pass, call.Args[0], visiting); value.kind == wrongTParameter {
			return wrongTValue{kind: wrongTAssertion, test: value.test}
		}
	}
	return wrongTValue{}
}

func isTestingTPointer(typ types.Type) bool {
	ptr, ok := types.Unalias(typ).(*types.Pointer)
	return ok && isNamedType(ptr.Elem(), "testing", "T")
}

func isTestifyAssertionsType(typ types.Type) bool {
	ptr, ok := types.Unalias(typ).(*types.Pointer)
	return ok && isTestifyNamedType(ptr.Elem(), "Assertions")
}
