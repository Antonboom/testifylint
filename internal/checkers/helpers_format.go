package checkers

import (
	"bytes"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/Antonboom/testifylint/internal/analysisutil"
)

// formatAsCallArgs joins a, b and c and returns bytes like `a, b, c`.
func formatAsCallArgs(pass *analysis.Pass, args ...ast.Expr) []byte {
	if len(args) == 0 {
		return []byte("")
	}

	var buf bytes.Buffer
	for i, arg := range args {
		buf.Write(analysisutil.NodeBytes(pass.Fset, arg))
		if i != len(args)-1 {
			buf.WriteString(", ")
		}
	}
	return buf.Bytes()
}

func formatAsString(pass *analysis.Pass, e ast.Expr) []byte {
	if se, ok := isBufferBytesCall(pass, e); ok {
		return []byte(analysisutil.NodeString(pass.Fset, se) + ".String()")
	}
	if hasBytesType(pass, e) {
		return []byte("string(" + analysisutil.NodeString(pass.Fset, e) + ")")
	}
	return analysisutil.NodeBytes(pass.Fset, e)
}

func isBufferBytesCall(pass *analysis.Pass, e ast.Expr) (ast.Node, bool) {
	ce, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, false
	}

	se, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}

	if !isIdentWithName("Bytes", se.Sel) {
		return nil, false
	}
	if t := pass.TypesInfo.TypeOf(se.X); t != nil {
		// NOTE(a.telyshev): This is a hack because the `bytes` package may not be imported,
		// and we cannot do a "true" comparison with the `Buffer` object.
		return se.X, strings.TrimPrefix(t.String(), "*") == "bytes.Buffer"
	}

	return nil, false
}
