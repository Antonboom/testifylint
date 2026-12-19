package checkers

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Antonboom/testifylint/internal/analysisutil"
	"github.com/Antonboom/testifylint/internal/testify"
)

func isSuiteMethod(pass *analysis.Pass, fDecl *ast.FuncDecl) bool {
	if fDecl.Recv == nil || len(fDecl.Recv.List) != 1 {
		return false
	}

	rcv := fDecl.Recv.List[0]
	return implementsTestifySuite(pass, rcv.Type)
}

func isSuiteTestMethod(name string) bool {
	return strings.HasPrefix(name, "Test")
}

func isSuiteServiceMethod(name string) bool {
	// https://github.com/stretchr/testify/blob/master/suite/interfaces.go
	switch name {
	case "T", "SetT", "SetS", "SetupSuite", "SetupTest", "TearDownSuite", "TearDownTest",
		"BeforeTest", "AfterTest", "HandleStats", "SetupSubTest", "TearDownSubTest":
		return true
	}
	return false
}

func isSuiteAfterTestMethod(pass *analysis.Pass, fDecl *ast.FuncDecl) bool {
	// https://github.com/stretchr/testify/blob/master/suite/interfaces.go
	switch fDecl.Name.Name {
	case "TearDownSuite", "TearDownTest", "AfterTest", "HandleStats", "TearDownSubTest":
	default:
		return false
	}
	if !isSuiteMethod(pass, fDecl) {
		return false
	}
	ifaceObj := analysisutil.ObjectOf(pass.Pkg, testify.SuitePkgPath, suiteMethodToInterface[fDecl.Name.Name])
	return ifaceObj != nil && implements(pass, fDecl.Recv.List[0].Type, ifaceObj)
}
