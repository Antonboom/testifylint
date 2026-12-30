package checkers

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

// Checker identifies a checker by name.
type Checker interface {
	Name() string
}

// RegularChecker checks a single assertion call described by CallMeta.
type RegularChecker interface {
	Checker
	Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic
}

// AdvancedChecker checks a package using the AST inspector.
type AdvancedChecker interface {
	Checker
	Check(pass *analysis.Pass, insp *inspector.Inspector) []analysis.Diagnostic
}
