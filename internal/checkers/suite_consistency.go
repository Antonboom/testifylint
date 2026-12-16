package checkers

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/Antonboom/testifylint/internal/analysisutil"
	"github.com/Antonboom/testifylint/internal/testify"
)

const (
	DefaultSuiteConsistencyReceiverName = "s"
	upperCamelNameTermPattern           = `[A-Z][a-zA-Z0-9]*`
)

var (
	// DefaultSuiteConsistencyTestNamePattern matches suite test method names in the form
	// Test<Name> or Test<Name>_<Variant>[_<Variant>...], where each term uses UpperCamelCase
	// and may contain digits after the first letter.
	//
	// Examples of matching names:
	//   - TestCreateUser
	//   - TestCreateUser_HTTP2
	//   - TestCreateUser_HTTP2_WithRetry3
	DefaultSuiteConsistencyTestNamePattern = regexp.MustCompile(
		"^Test" + upperCamelNameTermPattern + "(_" + upperCamelNameTermPattern + ")*$",
	)
	suiteRunnerVariantPattern = regexp.MustCompile(
		"^" + upperCamelNameTermPattern + "(_" + upperCamelNameTermPattern + ")*$",
	)
)

// SuiteConsistency detects inconsistent suite-related names:
//   - top-level suite runner names should be Test<SuiteName> or Test<SuiteName>_<Variant>;
//   - each suite type should use one of the configured receiver names consistently;
//   - suite test method names should match the configured pattern.
//
// The runner check looks for direct suite.Run calls in top-level Go tests
// that run a single named suite type.
//
// NOTE: It is fully implemented by Codex.
type SuiteConsistency struct {
	receiverNames       []string
	testNameRegexp      *regexp.Regexp
	suiteTHelperEnabled bool
}

// NewSuiteConsistency constructs SuiteConsistency checker.
func NewSuiteConsistency() *SuiteConsistency {
	return &SuiteConsistency{
		receiverNames:  []string{DefaultSuiteConsistencyReceiverName},
		testNameRegexp: DefaultSuiteConsistencyTestNamePattern,
	}
}

func (*SuiteConsistency) Name() string { return "suite-consistency" }

func (checker *SuiteConsistency) SetReceiverNames(names []string) *SuiteConsistency {
	checker.receiverNames = names
	return checker
}

func (checker *SuiteConsistency) SetTestNamePattern(pattern *regexp.Regexp) *SuiteConsistency {
	checker.testNameRegexp = pattern
	return checker
}

func (checker *SuiteConsistency) SetSuiteTHelperEnabled(enabled bool) *SuiteConsistency {
	checker.suiteTHelperEnabled = enabled
	return checker
}

func (checker *SuiteConsistency) Check(pass *analysis.Pass, insp *inspector.Inspector) (diagnostics []analysis.Diagnostic) {
	suiteRunObj := analysisutil.ObjectOf(pass.Pkg, testify.SuitePkgPath, "Run")
	suiteIface := analysisutil.ObjectOf(pass.Pkg, testify.SuitePkgPath, "TestingSuite")
	if suiteIface == nil {
		suiteIface = analysisutil.ObjectOfDependency(pass.Pkg, testify.SuitePkgPath, "TestingSuite")
	}
	if suiteIface == nil {
		return nil
	}

	runnerRenames := make(map[string][]int)
	var receiverMethods []*ast.FuncDecl
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(node ast.Node) {
		fd := node.(*ast.FuncDecl)

		if fd.Recv.NumFields() == 1 && implements(pass, fd.Recv.List[0].Type, suiteIface) {
			if len(checker.receiverNames) != 0 {
				receiverMethods = append(receiverMethods, fd)
			}
			if diag := checker.checkTestMethodName(fd); diag != nil {
				diagnostics = append(diagnostics, *diag)
			}
		}

		if suiteRunObj != nil {
			if diag, rename := checker.checkSuiteRunFunc(pass, fd, suiteRunObj); diag != nil {
				if rename != "" {
					runnerRenames[rename] = append(runnerRenames[rename], len(diagnostics))
				}
				diagnostics = append(diagnostics, *diag)
			}
		}
	})

	diagnostics = append(diagnostics, checker.checkReceivers(pass, receiverMethods)...)

	for _, indexes := range runnerRenames {
		if len(indexes) > 1 {
			for _, i := range indexes {
				diagnostics[i].SuggestedFixes = nil
			}
		}
	}

	return diagnostics
}

func (checker *SuiteConsistency) checkReceivers(
	pass *analysis.Pass, methods []*ast.FuncDecl,
) (diagnostics []analysis.Diagnostic) {
	// Prefer the highest-priority allowed name already used by each suite.
	priorities := make(map[*types.TypeName]int)
	for _, fd := range methods {
		recv := fd.Recv.List[0]
		if len(recv.Names) == 0 {
			continue
		}
		priority := slices.Index(checker.receiverNames, recv.Names[0].Name)
		if priority < 0 {
			continue
		}
		suite := suiteTypeName(pass.TypesInfo.TypeOf(recv.Type))
		if current, ok := priorities[suite]; !ok || priority < current {
			priorities[suite] = priority
		}
	}

	for _, fd := range methods {
		suite := suiteTypeName(pass.TypesInfo.TypeOf(fd.Recv.List[0].Type))
		expectedName := checker.receiverNames[priorities[suite]]
		if diag := checker.checkReceiver(pass, fd, expectedName); diag != nil {
			diagnostics = append(diagnostics, *diag)
		}
	}
	return diagnostics
}

func (checker *SuiteConsistency) checkReceiver(pass *analysis.Pass, fd *ast.FuncDecl, expectedName string) *analysis.Diagnostic {
	rcv := fd.Recv.List[0]
	if len(rcv.Names) != 1 || rcv.Names[0] == nil {
		msg := "suite receiver should be named " + expectedName
		return newDiagnostic(checker.Name(), fd, msg)
	}

	currentName := rcv.Names[0]
	if currentName.Name == expectedName {
		return nil
	}

	msg := fmt.Sprintf("suite receiver name %s does not match configured name %s", currentName.Name, expectedName)
	if checker.suiteTHelperEnabled && isSuiteMethod(pass, fd) && missingSuiteHelperCall(pass, fd) != "" {
		// Let suite-thelper insert the call before renaming its receiver.
		return newDiagnostic(checker.Name(), currentName, msg)
	}

	edits := receiverRenameEdits(pass, fd, currentName, expectedName)
	if edits == nil {
		return newDiagnostic(checker.Name(), currentName, msg)
	}

	return newDiagnostic(checker.Name(), currentName, msg, analysis.SuggestedFix{
		Message:   "Rename receiver to " + expectedName,
		TextEdits: edits,
	})
}

func (checker *SuiteConsistency) checkTestMethodName(fd *ast.FuncDecl) *analysis.Diagnostic {
	if fd.Name == nil || !isSuiteTestMethod(fd.Name.Name) || checker.testNameRegexp == nil {
		return nil
	}
	if checker.testNameRegexp.MatchString(fd.Name.Name) {
		return nil
	}

	msg := fmt.Sprintf("suite test method name %s does not match pattern %s", fd.Name.Name, checker.testNameRegexp)
	return newDiagnostic(checker.Name(), fd.Name, msg)
}

func (checker *SuiteConsistency) checkSuiteRunFunc(pass *analysis.Pass,
	fd *ast.FuncDecl, suiteRunObj types.Object,
) (diag *analysis.Diagnostic, fixName string) {
	if !isStdTestFunc(pass, fd) {
		return nil, ""
	}

	suiteType := singleSuiteRunType(pass, fd.Body, suiteRunObj)
	if suiteType == nil {
		return nil, ""
	}

	expectedName := "Test" + suiteType.Name()
	if !isStdTestName(expectedName) || isValidSuiteRunnerName(fd.Name.Name, expectedName) {
		return nil, ""
	}

	msg := fmt.Sprintf("suite test function name %s does not match suite name (expected %s or %s_<Variant>)",
		fd.Name.Name, expectedName, expectedName)
	// References to an internal test's runner may also occur in the external test package.
	if !isExternalTestPackage(pass) || strings.HasPrefix(fd.Name.Name, expectedName+"_") {
		return newDiagnostic(checker.Name(), fd.Name, msg), ""
	}

	edits := runnerRenameEdits(pass, fd.Name, expectedName)
	if edits == nil {
		return newDiagnostic(checker.Name(), fd.Name, msg), ""
	}

	return newDiagnostic(checker.Name(), fd.Name, msg, analysis.SuggestedFix{
		Message:   "Rename to " + expectedName,
		TextEdits: edits,
	}), expectedName
}

func isValidSuiteRunnerName(name, expectedName string) bool {
	if name == expectedName {
		return true
	}
	suffix, ok := strings.CutPrefix(name, expectedName+"_")
	if !ok {
		return false
	}

	return suiteRunnerVariantPattern.MatchString(suffix)
}

func singleSuiteRunType(pass *analysis.Pass, body *ast.BlockStmt, suiteRunObj types.Object) *types.TypeName {
	var suiteType *types.TypeName
	ambiguous := false
	ast.Inspect(body, func(node ast.Node) bool {
		if _, nested := node.(*ast.FuncLit); nested || ambiguous {
			return false
		}

		ce, ok := node.(*ast.CallExpr)
		if !ok || len(ce.Args) != 2 || typeutil.Callee(pass.TypesInfo, ce) != suiteRunObj {
			return true
		}

		typ := suiteTypeName(pass.TypesInfo.TypeOf(ce.Args[1]))
		if typ == nil || (suiteType != nil && typ != suiteType) {
			ambiguous = true
			return false
		}
		suiteType = typ
		return true
	})
	if ambiguous {
		return nil
	}
	return suiteType
}

func suiteTypeName(typ types.Type) *types.TypeName {
	if typ == nil {
		return nil
	}
	typ = types.Unalias(typ)
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(ptr.Elem())
	}

	named, ok := typ.(*types.Named)
	if !ok || types.IsInterface(named) {
		return nil
	}
	return named.Obj()
}

func receiverRenameEdits(pass *analysis.Pass, fd *ast.FuncDecl, original *ast.Ident, proposedName string) []analysis.TextEdit {
	receiverObj := pass.TypesInfo.Defs[original]
	if receiverObj == nil {
		return nil
	}

	edits := []analysis.TextEdit{{
		Pos:     original.Pos(),
		End:     original.End(),
		NewText: []byte(proposedName),
	}}
	conflict := false
	ast.Inspect(fd, func(node ast.Node) bool {
		if conflict {
			return false
		}

		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}

		// Introducing a receiver with this name can both collide with local
		// declarations and shadow existing uses of an outer name.
		if id.Name == proposedName && (pass.TypesInfo.Defs[id] != nil || pass.TypesInfo.Uses[id] != nil) {
			conflict = true
			return false
		}

		if pass.TypesInfo.Uses[id] == receiverObj {
			edits = append(edits, analysis.TextEdit{
				Pos:     id.Pos(),
				End:     id.End(),
				NewText: []byte(proposedName),
			})
		}
		return true
	})
	if conflict {
		return nil
	}
	return edits
}

func runnerRenameEdits(pass *analysis.Pass, name *ast.Ident, proposedName string) []analysis.TextEdit {
	obj := pass.TypesInfo.Defs[name]
	if obj == nil || pass.Pkg.Scope().Lookup(proposedName) != nil {
		return nil
	}
	for _, file := range pass.Files {
		if scope := pass.TypesInfo.Scopes[file]; scope != nil && scope.Lookup(proposedName) != nil {
			return nil
		}
	}

	edits := []analysis.TextEdit{{
		Pos:     name.Pos(),
		End:     name.End(),
		NewText: []byte(proposedName),
	}}
	for id, useObj := range pass.TypesInfo.Uses {
		if useObj != obj {
			continue
		}
		if scope := pass.Pkg.Scope().Innermost(id.Pos()); scope != nil {
			if _, shadow := scope.LookupParent(proposedName, id.Pos()); shadow != nil {
				return nil
			}
		}
		edits = append(edits, analysis.TextEdit{
			Pos:     id.Pos(),
			End:     id.End(),
			NewText: []byte(proposedName),
		})
	}
	return edits
}
