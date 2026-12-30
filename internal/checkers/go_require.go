package checkers

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/Antonboom/testifylint/internal/analysisutil"
)

const (
	goRequireFnReportFormat          = "%s contains assertions that must only be used in the goroutine running the test function"
	goRequireCallReportFormat        = "%s must only be used in the goroutine running the test function"
	goRequireHTTPHandlerReportFormat = "do not use %s in http handlers"
)

// GoRequire takes the idea from go vet's "testinggoroutine" check
// and detects the use of the require package's functions or assert.FailNow in non-test goroutines
// as well as inline function literals passed to sync.WaitGroup.Go.
//
//	go func() {
//		conn, err = lis.Accept()
//		require.NoError(t, err)
//
//		if assert.Error(err) {
//			assert.FailNow(t, msg)
//		}
//	}()
//
//	var wg sync.WaitGroup
//	wg.Go(func() {
//		conn, err = lis.Accept()
//		require.NoError(t, err)
//	})
//
// Indirect goroutine callbacks, such as `go callback()` or `wg.Go(callback)`, are not supported.
type GoRequire struct {
	ignoreHTTPHandlers bool
}

// NewGoRequire constructs GoRequire checker.
func NewGoRequire() *GoRequire { return new(GoRequire) }
func (GoRequire) Name() string { return "go-require" }

func (checker *GoRequire) SetIgnoreHTTPHandlers(v bool) *GoRequire {
	checker.ignoreHTTPHandlers = v
	return checker
}

// Check should be consistent with
// https://cs.opensource.google/go/x/tools/+/master:go/analysis/passes/testinggoroutine/testinggoroutine.go
//
// But due to the fact that the Check covers cases missed by go vet,
// the implementation turned out to be terribly complicated.
//
// In simple words, the algorithm is as follows:
//   - we walk along the call tree and record whether we are in the test goroutine or not;
//   - if we are in a test goroutine, then require is allowed. Otherwise, it is not.
//   - when we encounter the launch of a subtest or a `go` statement, the status changes;
//   - in order to restore the correct status when exiting the current function,
//     we have to store a stack of statuses (inGoroutineRunningTestFunc).
//
// Other test functions called in the test function are also analyzed to make a verdict about the current function.
// Each search visits a function at most once to handle recursive calls.
// Functions known to contain terminating assertions are cached across searches.
// Also, because of this, we have to pre-collect a list of test function declarations (testsDecls).
func (checker GoRequire) Check(pass *analysis.Pass, insp *inspector.Inspector) (diagnostics []analysis.Diagnostic) {
	testsDecls := make(funcDeclarations)
	for fd := range inspector.All[*ast.FuncDecl](insp) {
		if isTestingFuncOrMethod(pass, fd) {
			if tf, ok := pass.TypesInfo.ObjectOf(fd.Name).(*types.Func); ok {
				testsDecls[tf] = fd
			}
		}
	}

	var inGoroutineRunningTestFunc stack[bool]
	terminatingFuncs := make(map[*ast.FuncDecl]bool)

	nodesFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
		(*ast.FuncType)(nil),
		(*ast.GoStmt)(nil),
		(*ast.CallExpr)(nil),
	}
	insp.Nodes(nodesFilter, func(node ast.Node, push bool) bool {
		if fd, ok := node.(*ast.FuncDecl); ok {
			if !isTestingFuncOrMethod(pass, fd) {
				return false
			}

			if push {
				inGoroutineRunningTestFunc.Push(true)
			} else {
				inGoroutineRunningTestFunc.Pop()
			}
			return true
		}

		if ft, ok := node.(*ast.FuncType); ok {
			if !isTestingAnonymousFunc(pass, ft) {
				return false
			}

			if push {
				inGoroutineRunningTestFunc.Push(true)
			} else {
				inGoroutineRunningTestFunc.Pop()
			}
			return true
		}

		if _, ok := node.(*ast.GoStmt); ok {
			if push {
				inGoroutineRunningTestFunc.Push(false)
			} else {
				inGoroutineRunningTestFunc.Pop()
			}
			return true
		}

		ce := node.(*ast.CallExpr)
		if isWaitGroupGoCall(pass, ce) {
			if push {
				inGoroutineRunningTestFunc.Push(false)
			} else {
				inGoroutineRunningTestFunc.Pop()
			}
			return true
		}

		if isSubTestRun(pass, ce) || isInlineTestCleanupCall(pass, ce) {
			if push {
				// t.Run starts a new test goroutine. t.Cleanup runs the callback in
				// the test goroutine even if a worker goroutine registered it.
				// Allow require inside the callback and restore the caller's context on exit.
				inGoroutineRunningTestFunc.Push(true)
			} else {
				inGoroutineRunningTestFunc.Pop()
			}
			return true
		}

		if !push {
			return false
		}
		if inGoroutineRunningTestFunc.Len() == 0 {
			// Insufficient info.
			return true
		}
		if inGoroutineRunningTestFunc.Last() {
			// We are in the testing goroutine and can skip any assertion checks.
			return true
		}

		testifyCall := NewCallMeta(pass, ce)
		if testifyCall != nil {
			switch checker.checkCall(testifyCall) {
			case goRequireVerdictRequire:
				d := newDiagnostic(checker.Name(), testifyCall, fmt.Sprintf(goRequireCallReportFormat, "require"))
				diagnostics = append(diagnostics, *d)

			case goRequireVerdictAssertFailNow:
				d := newDiagnostic(checker.Name(), testifyCall, fmt.Sprintf(goRequireCallReportFormat, testifyCall))
				diagnostics = append(diagnostics, *d)

			case goRequireVerdictNoExit:
			}
			return false
		}

		// Case of nested function call.
		{
			calledFd := testsDecls.Get(pass, ce)
			if calledFd == nil {
				return true
			}

			visited := make(map[*ast.FuncDecl]bool)
			if checker.checkFunc(pass, calledFd, testsDecls, terminatingFuncs, visited) {
				caller := analysisutil.NodeString(pass.Fset, ce.Fun)
				d := newDiagnostic(checker.Name(), ce, fmt.Sprintf(goRequireFnReportFormat, caller))
				diagnostics = append(diagnostics, *d)
			}
		}
		return true
	})

	if !checker.ignoreHTTPHandlers {
		diagnostics = append(diagnostics, checker.checkHTTPHandlers(pass, insp)...)
	}

	return diagnostics
}

func (checker GoRequire) checkHTTPHandlers(pass *analysis.Pass, insp *inspector.Inspector) (diagnostics []analysis.Diagnostic) {
	insp.Root().Inspect([]ast.Node{(*ast.CallExpr)(nil)}, func(cursor inspector.Cursor) bool {
		fID := findSurroundingFunc(pass, cursor)
		if fID == nil || !fID.meta.isHTTPHandler {
			return true
		}

		testifyCall := NewCallMeta(pass, cursor.Node().(*ast.CallExpr))
		if testifyCall == nil {
			return true
		}

		switch checker.checkCall(testifyCall) {
		case goRequireVerdictRequire:
			d := newDiagnostic(checker.Name(), testifyCall, fmt.Sprintf(goRequireHTTPHandlerReportFormat, "require"))
			diagnostics = append(diagnostics, *d)

		case goRequireVerdictAssertFailNow:
			d := newDiagnostic(checker.Name(), testifyCall, fmt.Sprintf(goRequireHTTPHandlerReportFormat, testifyCall))
			diagnostics = append(diagnostics, *d)

		case goRequireVerdictNoExit:
		}
		return false
	})
	return diagnostics
}

func (checker GoRequire) checkFunc(
	pass *analysis.Pass,
	fd *ast.FuncDecl,
	testsDecls funcDeclarations,
	terminatingFuncs map[*ast.FuncDecl]bool,
	visited map[*ast.FuncDecl]bool,
) (terminates bool) {
	if terminatingFuncs[fd] {
		return true
	}
	if visited[fd] {
		return false
	}
	visited[fd] = true

	ast.Inspect(fd, func(node ast.Node) bool {
		if terminates {
			return false
		}

		if _, ok := node.(*ast.GoStmt); ok {
			return false
		}

		ce, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}

		// Like a go statement, WaitGroup.Go runs the function in a separate goroutine.
		if isWaitGroupGoCall(pass, ce) {
			return false
		}

		// t.Cleanup defers the callback until the test finishes.
		if isInlineTestCleanupCall(pass, ce) {
			return false
		}

		testifyCall := NewCallMeta(pass, ce)
		if testifyCall != nil {
			terminates = checker.checkCall(testifyCall) != goRequireVerdictNoExit
			return false
		}

		// Case of nested function call.
		{
			calledFd := testsDecls.Get(pass, ce)
			if calledFd == nil {
				return true
			}
			terminates = checker.checkFunc(pass, calledFd, testsDecls, terminatingFuncs, visited)
			return !terminates
		}
	})

	// NOTE(a.telyshev): A negative result can be incomplete inside a recursive call cycle.
	if terminates {
		terminatingFuncs[fd] = true
	}
	return terminates
}

type goRequireVerdict int

const (
	goRequireVerdictNoExit goRequireVerdict = iota
	goRequireVerdictRequire
	goRequireVerdictAssertFailNow
)

func (checker GoRequire) checkCall(call *CallMeta) goRequireVerdict {
	if !call.IsAssert {
		return goRequireVerdictRequire
	}
	if call.Fn.NameFTrimmed == "FailNow" {
		return goRequireVerdictAssertFailNow
	}
	return goRequireVerdictNoExit
}

type funcDeclarations map[*types.Func]*ast.FuncDecl

// Get returns the declaration of a called function or method.
// Currently, only static calls within the same package are supported. Otherwise, Get returns nil.
func (fd funcDeclarations) Get(pass *analysis.Pass, ce *ast.CallExpr) *ast.FuncDecl {
	return fd[typeutil.StaticCallee(pass.TypesInfo, ce)]
}

// isWaitGroupGoCall returns true if ce is a call to (*sync.WaitGroup).Go, introduced in Go 1.25.
func isWaitGroupGoCall(pass *analysis.Pass, ce *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(pass.TypesInfo, ce)
	if fn == nil || fn.Name() != "Go" {
		return false
	}

	rcv := fn.Signature().Recv()
	if rcv == nil {
		return false
	}

	t := rcv.Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return isNamedType(t, "sync", "WaitGroup")
}
