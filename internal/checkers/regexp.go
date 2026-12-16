package checkers

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Regexp detects situations like
//
//	assert.Regexp(t, regexp.MustCompile(`\[.*\] DEBUG \(.*TestNew.*\): message`), out)
//	assert.NotRegexp(t, regexp.MustCompile(`\[.*\] TRACE message`), out)
//	assert.Regexp(t, []byte(`\w+`), out)
//
// and requires
//
//	assert.Regexp(t, `\[.*\] DEBUG \(.*TestNew.*\): message`, out)
//	assert.NotRegexp(t, `\[.*\] TRACE message`, out)
//	assert.Regexp(t, `\w+`, out)
type Regexp struct{}

// NewRegexp constructs Regexp checker.
func NewRegexp() Regexp     { return Regexp{} }
func (Regexp) Name() string { return "regexp" }

func (checker Regexp) Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic {
	switch call.Fn.NameFTrimmed {
	default:
		return nil
	case "Regexp", "NotRegexp":
	}

	// Package functions take TestingT first. Method expressions take an explicit receiver.
	patternIndex := 0
	selection := pass.TypesInfo.Selections[call.Selector]
	if call.IsPkg() || (selection != nil && selection.Kind() == types.MethodExpr) {
		patternIndex = 1
	}
	if len(call.ArgsRaw) <= patternIndex {
		return nil
	}

	pattern := call.ArgsRaw[patternIndex]

	ce, ok := pattern.(*ast.CallExpr)
	if ok && len(ce.Args) == 1 && isRegexpMustCompileCall(pass, ce) {
		return newRemoveMustCompileDiagnostic(pass, checker.Name(), call, ce, ce.Args[0])
	}

	assertionPkg := pass.TypesInfo.ObjectOf(call.Selector.Sel).Pkg()
	if t := pass.TypesInfo.TypeOf(pattern); t != nil && !isRegexpPatternType(t, assertionPkg) {
		return newDiagnostic(checker.Name(), call,
			"use string or *regexp.Regexp as the first argument")
	}
	return nil
}

func isRegexpPatternType(t types.Type, assertionPkg *types.Package) bool {
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return canBeRegexpPattern(t.Constraint().Underlying().(*types.Interface), assertionPkg)
	case *types.Basic:
		return t.Info()&types.IsString != 0
	case *types.Pointer:
		return isNamedType(t.Elem(), "regexp", "Regexp")
	default:
		return false
	}
}

func canBeRegexpPattern(constraint *types.Interface, assertionPkg *types.Package) bool {
	if types.Satisfies(types.Typ[types.String], constraint) {
		return true
	}

	// Use Testify's dependencies to find *regexp.Regexp even if the caller does not import regexp.
	for _, pkg := range typeutil.Dependencies(assertionPkg) {
		if pkg.Path() == "regexp" {
			rx := pkg.Scope().Lookup("Regexp")
			return types.Satisfies(types.NewPointer(rx.Type()), constraint)
		}
	}
	return true
}
