package checkers

import (
	"go/ast"
	"go/token"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

const requireErrorReport = "for error assertions use require"

// RequireError detects error assertions like
//
//	assert.Error(t, err) // s.Error(err), s.Assert().Error(err)
//	assert.ErrorIs(t, err, io.EOF)
//	assert.ErrorAs(t, err, &target)
//	assert.EqualError(t, err, "end of file")
//	assert.ErrorContains(t, err, "end of file")
//	assert.NoError(t, err)
//	assert.NotErrorIs(t, err, io.EOF)
//
// and requires
//
//	require.Error(t, err) // s.Require().Error(err), s.Require().Error(err)
//	require.ErrorIs(t, err, io.EOF)
//	require.ErrorAs(t, err, &target)
//	...
//
// RequireError ignores:
// - assertions in the `if` condition;
// - assertions in the bool expression;
// - the entire `if-else[-if]` block, if there is an assertion in any `if` condition;
// - assertions at the end of a function or immediately before a simple return;
// - assertions in an explicit goroutine (including `http.Handler` and inline `sync.WaitGroup.Go` calls);
// - assertions in an explicit testing cleanup function or suite teardown methods;
// - sequences of NoError assertions.
//
// Indirect goroutine callbacks, such as `go callback()` or `wg.Go(callback)`, are not supported.
type RequireError struct {
	fnPattern *regexp.Regexp
}

// NewRequireError constructs RequireError checker.
func NewRequireError() *RequireError { return new(RequireError) }
func (RequireError) Name() string    { return "require-error" }

func (checker *RequireError) SetFnPattern(p *regexp.Regexp) *RequireError {
	if p != nil {
		checker.fnPattern = p
	}
	return checker
}

func (checker RequireError) Check(pass *analysis.Pass, insp *inspector.Inspector) []analysis.Diagnostic {
	callsByFunc := make(map[funcID][]*callMeta)

	// Stage 1. Collect meta information about any calls inside functions.

	insp.Root().Inspect([]ast.Node{(*ast.CallExpr)(nil)}, func(cursor inspector.Cursor) bool {
		fID := findSurroundingFunc(pass, cursor)
		if fID == nil {
			return true
		}

		parent := cursor.UnparenEnclosing().Parent()
		if unary, ok := parent.Node().(*ast.UnaryExpr); ok && unary.Op == token.NOT {
			parent = parent.UnparenEnclosing().Parent()
		}
		_, prevIsIfStmt := parent.Node().(*ast.IfStmt)
		_, prevIsAssignStmt := parent.Node().(*ast.AssignStmt)
		_, prevPrevIsIfStmt := parent.Parent().Node().(*ast.IfStmt)
		inIfCond := prevIsIfStmt || (prevPrevIsIfStmt && prevIsAssignStmt)

		_, inBoolExpr := parent.Node().(*ast.BinaryExpr)

		callExpr := cursor.Node().(*ast.CallExpr)
		testifyCall := NewCallMeta(pass, callExpr)

		call := &callMeta{
			testifyCall:  testifyCall,
			rootIf:       findRootIf(cursor),
			isLast:       testifyCall != nil && fID.meta.isLastStatement(cursor),
			parentBlock:  findNearestNode[*ast.BlockStmt](cursor),
			inIfCond:     inIfCond,
			inBoolExpr:   inBoolExpr,
			inNoErrorSeq: false, // Will be filled in below.
		}

		callsByFunc[*fID] = append(callsByFunc[*fID], call)
		return testifyCall == nil // Do not support asserts in asserts.
	})

	// Stage 2. Analyze calls and block context.

	var diagnostics []analysis.Diagnostic

	callsByBlock := map[*ast.BlockStmt][]*callMeta{}
	for _, calls := range callsByFunc {
		for _, c := range calls {
			if b := c.parentBlock; b != nil {
				callsByBlock[b] = append(callsByBlock[b], c)
			}
		}
	}

	markCallsInNoErrorSequence(callsByBlock)

	for funcInfo, calls := range callsByFunc {
		if m := funcInfo.meta; m.isTestCleanup || m.isSuiteTeardown || m.isGoroutine || m.isHTTPHandler {
			continue
		}
		for _, c := range calls {
			if c.testifyCall == nil {
				continue
			}
			if c.testifyCall.Obj != nil && c.testifyCall.Obj.Name() != "Assertions" {
				continue
			}
			if !c.testifyCall.IsAssert {
				continue
			}
			switch c.testifyCall.Fn.NameFTrimmed {
			default:
				continue
			case "Error", "ErrorIs", "ErrorAs", "EqualError", "ErrorContains", "NoError", "NotErrorIs":
			}

			if needToSkipBasedOnContext(c, calls) {
				continue
			}
			if p := checker.fnPattern; p != nil && !p.MatchString(c.testifyCall.Fn.Name) {
				continue
			}

			diagnostics = append(diagnostics,
				*newDiagnostic(checker.Name(), c.testifyCall, requireErrorReport))
		}
	}

	return diagnostics
}

func needToSkipBasedOnContext(currCall *callMeta, otherCalls []*callMeta) bool {
	if currCall.inIfCond || currCall.inBoolExpr || currCall.inNoErrorSeq || currCall.isLast {
		return true
	}

	if currCall.rootIf != nil {
		for _, rootCall := range otherCalls {
			if (rootCall.rootIf == currCall.rootIf) && rootCall.inIfCond {
				// Skip assertions in the entire if-else[-if] block, if any `if` condition contains an assertion.
				return true
			}
		}
	}

	return false
}

func findRootIf(cursor inspector.Cursor) *ast.IfStmt {
	for root := range cursor.Enclosing((*ast.IfStmt)(nil)) {
		for {
			parent := root.Parent()
			if _, ok := parent.Node().(*ast.IfStmt); !ok {
				return root.Node().(*ast.IfStmt)
			}
			root = parent
		}
	}
	return nil
}

func markCallsInNoErrorSequence(callsByBlock map[*ast.BlockStmt][]*callMeta) {
	for _, calls := range callsByBlock {
		for i, c := range calls {
			if c.testifyCall == nil {
				continue
			}

			var prevIsNoError bool
			if i > 0 {
				if prev := calls[i-1].testifyCall; prev != nil {
					prevIsNoError = isNoErrorAssertion(prev.Fn.Name)
				}
			}

			var nextIsNoError bool
			if i < len(calls)-1 {
				if next := calls[i+1].testifyCall; next != nil {
					nextIsNoError = isNoErrorAssertion(next.Fn.Name)
				}
			}

			if isNoErrorAssertion(c.testifyCall.Fn.Name) && (prevIsNoError || nextIsNoError) {
				calls[i].inNoErrorSeq = true
			}
		}
	}
}

type callMeta struct {
	testifyCall  *CallMeta
	rootIf       *ast.IfStmt // The root `if` in if-else[-if] chain.
	isLast       bool
	parentBlock  *ast.BlockStmt
	inIfCond     bool // True for code like `if assert.ErrorAs(t, err, &target) {`.
	inBoolExpr   bool // True for code like `assert.Error(t, err) && assert.ErrorContains(t, err, "value")`
	inNoErrorSeq bool // True for sequence of `assert.NoError` assertions.
}

func isNoErrorAssertion(fnName string) bool {
	return (fnName == "NoError") || (fnName == "NoErrorf")
}
