package checkers

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/Antonboom/testifylint/internal/analysisutil"
	"github.com/Antonboom/testifylint/internal/testify"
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

	if len(call.Args) == 0 {
		return nil
	}

	pattern := call.Args[0]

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

	// assert imports regexp directly. require reaches it through assert.
	rx := analysisutil.ObjectOf(assertionPkg, "regexp", "Regexp")
	if rx == nil {
		if assertRegexp := analysisutil.ObjectOf(assertionPkg, testify.AssertPkgPath, "Regexp"); assertRegexp != nil {
			rx = analysisutil.ObjectOf(assertRegexp.Pkg(), "regexp", "Regexp")
		}
	}
	return rx == nil || types.Satisfies(types.NewPointer(rx.Type()), constraint)
}
