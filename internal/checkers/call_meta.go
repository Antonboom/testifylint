package checkers

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/Antonboom/testifylint/internal/analysisutil"
	"github.com/Antonboom/testifylint/internal/testify"
)

// CallMeta describes a call to an assertion function or method, for example
//
//	assert.Equal(t, 42, result, "helpful comment")
type CallMeta struct {
	// Call stores the original AST call expression.
	Call *ast.CallExpr
	// Range contains the start and end positions of the assertion call.
	analysis.Range
	// Obj identifies the Assertions or CollectT receiver. It is nil for package-level calls.
	Obj types.Object
	// IsAssert is true for calls to functions or methods from "testify/assert".
	IsAssert bool
	// Selector is the AST expression of "assert.Equal".
	Selector *ast.SelectorExpr
	// SelectorXStr is the expression before the dot, e.g. "assert".
	SelectorXStr string
	// Fn describes the assertion function.
	Fn FnMeta
	// Args contains the assertion arguments after removing the testing argument.
	// For example, [42, result, "helpful comment"].
	Args []ast.Expr
	// ArgsRaw contains the original arguments, e.g. [t, 42, result, "helpful comment"].
	ArgsRaw []ast.Expr
}

func (c CallMeta) String() string {
	return c.SelectorXStr + "." + c.Fn.Name
}

// IsPkg reports whether the call is to a package-level function.
func (c CallMeta) IsPkg() bool {
	return c.Obj == nil
}

// FnMeta describes an assertion function such as "Equal".
type FnMeta struct {
	// Range contains the start and end positions of the function name.
	analysis.Range
	// Name is a function name.
	Name string
	// NameFTrimmed is the function name without the "f" suffix.
	NameFTrimmed string
	// IsFmt is true for formatted assertions such as "Equalf".
	IsFmt bool
	// Signature is the assertion's signature.
	Signature *types.Signature
}

// NewCallMeta describes a `testify` assertion call. It returns nil for other calls.
func NewCallMeta(pass *analysis.Pass, ce *ast.CallExpr) *CallMeta {
	funcObj, ok := typeutil.Callee(pass.TypesInfo, ce).(*types.Func)
	if !ok {
		return nil
	}

	sig := funcObj.Type().(*types.Signature) // NOTE(a.telyshev): Func's Type() is always a *Signature.

	se, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok || se.Sel == nil {
		return nil
	}
	fnName := se.Sel.Name

	var obj types.Object
	var pkg *types.Package

	// NOTE(a.telyshev): For a promoted method, Recv() gives the embedded type
	// (e.g. suite.Suite), while SelectorExpr.X has the embedding type (e.g. MySuite).

	if rcv := sig.Recv(); rcv != nil { //nolint:nestif // Types hell.
		if ptr, ok := rcv.Type().(*types.Pointer); ok {
			// Examples:
			// s.Assert         -> method of *suite.Suite        -> package suite ("vendor/github.com/stretchr/testify/suite")
			// s.Assert().Equal -> method of *assert.Assertions  -> package assert ("vendor/github.com/stretchr/testify/assert")
			// s.Equal          -> method of *assert.Assertions  -> package assert ("vendor/github.com/stretchr/testify/assert")
			// reqObj.Falsef    -> method of *require.Assertions -> package require ("vendor/github.com/stretchr/testify/require")
			// collect.Errorf   -> method of *assert.CollectT    -> package assert ("vendor/github.com/stretchr/testify/assert")
			obj = ptr.Elem().(*types.Named).Obj()
			pkg = obj.Pkg()
		}
	} else if id, isIdent := se.X.(*ast.Ident); isIdent {
		if selObj := pass.TypesInfo.ObjectOf(id); selObj != nil {
			if pkgName, ok := selObj.(*types.PkgName); ok {
				// Examples:
				// assert.False      -> assert  -> package assert ("vendor/github.com/stretchr/testify/assert")
				// require.NotEqualf -> require -> package require ("vendor/github.com/stretchr/testify/require")
				pkg = pkgName.Imported()
			}
		}
	}
	if pkg == nil {
		return nil
	}

	isAssert := analysisutil.IsPkg(pkg, testify.AssertPkgName, testify.AssertPkgPath)
	isRequire := analysisutil.IsPkg(pkg, testify.RequirePkgName, testify.RequirePkgPath)
	if !isAssert && !isRequire {
		return nil
	}

	args := ce.Args
	if obj == nil { // NOTE(a.telyshev): Remove the testing argument from package-level assertions when present.
		args = trimTArg(pass, args)
	}

	return &CallMeta{
		Call:         ce,
		Range:        ce,
		Obj:          obj,
		IsAssert:     isAssert,
		Selector:     se,
		SelectorXStr: analysisutil.NodeString(pass.Fset, se.X),
		Fn: FnMeta{
			Range:        se.Sel,
			Name:         fnName,
			NameFTrimmed: strings.TrimSuffix(fnName, "f"),
			IsFmt:        strings.HasSuffix(fnName, "f"),
			Signature:    sig,
		},
		Args:    args,
		ArgsRaw: ce.Args,
	}
}

func trimTArg(pass *analysis.Pass, args []ast.Expr) []ast.Expr {
	if len(args) == 0 {
		return args
	}

	if implementsTestingT(pass, args[0]) {
		return args[1:]
	}
	return args
}
