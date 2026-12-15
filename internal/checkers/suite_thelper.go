package checkers

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/Antonboom/testifylint/internal/analysisutil"
)

// SuiteTHelper requires t.Helper() call in suite helpers:
//
//	func (s *RoomSuite) assertRoomRound(roundID RoundID) {
//		s.T().Helper()
//		s.Equal(roundID, s.getRoom().CurrentRound.ID)
//	}
type SuiteTHelper struct{}

// NewSuiteTHelper constructs SuiteTHelper checker.
func NewSuiteTHelper() SuiteTHelper { return SuiteTHelper{} }
func (SuiteTHelper) Name() string   { return "suite-thelper" }

func (checker SuiteTHelper) Check(pass *analysis.Pass, insp *inspector.Inspector) (diagnostics []analysis.Diagnostic) {
	insp.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(node ast.Node) {
		fd := node.(*ast.FuncDecl)
		if !isSuiteMethod(pass, fd) {
			return
		}

		helperCallStr := missingSuiteHelperCall(pass, fd)
		if helperCallStr == "" {
			return
		}

		firstStmt := fd.Body.List[0]
		msg := "suite helper method must start with " + helperCallStr
		d := newDiagnostic(checker.Name(), fd, msg, analysis.SuggestedFix{
			Message: fmt.Sprintf("Insert %#q", helperCallStr),
			TextEdits: []analysis.TextEdit{
				{
					Pos:     firstStmt.Pos(),
					End:     firstStmt.Pos(), // Pure insertion.
					NewText: []byte(helperCallStr + "\n\n"),
				},
			},
		})
		diagnostics = append(diagnostics, *d)
	})
	return diagnostics
}

// missingSuiteHelperCall returns the call to insert in a suite method, if needed.
func missingSuiteHelperCall(pass *analysis.Pass, fd *ast.FuncDecl) string {
	if ident := fd.Name; ident == nil || isSuiteTestMethod(ident.Name) || isSuiteServiceMethod(ident.Name) {
		return ""
	}
	names := fd.Recv.List[0].Names
	if len(names) != 1 || names[0] == nil || names[0].Name == "_" || !fnContainsAssertions(pass, fd) {
		return ""
	}

	call := names[0].Name + ".T().Helper()"
	if analysisutil.NodeString(pass.Fset, fd.Body.List[0]) == call {
		return ""
	}
	return call
}
