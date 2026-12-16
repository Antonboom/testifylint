package checkers

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Regexp detects situations like
//
//	assert.Regexp(t, regexp.MustCompile(`\[.*\] DEBUG \(.*TestNew.*\): message`), out)
//	assert.NotRegexp(t, regexp.MustCompile(`\[.*\] TRACE message`), out)
//
// and requires
//
//	assert.Regexp(t, `\[.*\] DEBUG \(.*TestNew.*\): message`, out)
//	assert.NotRegexp(t, `\[.*\] TRACE message`, out)
//
// Also detects situations like
//
//	assert.Regexp(t, []byte(`\w+`), str)
//
// and requires
//
//	assert.Regexp(t, `\w+`, str) // or *regexp.Regexp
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

	if t := pass.TypesInfo.TypeOf(pattern); t != nil && !isRegexpPatternType(t) {
		return newDiagnostic(checker.Name(), call,
			"use string or *regexp.Regexp as the first argument")
	}
	return nil
}

func isRegexpPatternType(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		// The concrete type depends on instantiation, e.g. T ~string can be string.
		return true
	case *types.Basic:
		return t.Info()&types.IsString != 0
	case *types.Pointer:
		return isNamedType(t.Elem(), "regexp", "Regexp")
	default:
		return false
	}
}
