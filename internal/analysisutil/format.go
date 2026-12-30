package analysisutil

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
)

// NodeString formats an AST node as Go source code.
// It returns an empty string if formatting fails.
func NodeString(fset *token.FileSet, node ast.Node) string {
	if v := formatNode(fset, node); v != nil {
		return v.String()
	}
	return ""
}

// NodeBytes formats an AST node as a byte slice.
// It returns nil if formatting fails.
func NodeBytes(fset *token.FileSet, node ast.Node) []byte {
	if v := formatNode(fset, node); v != nil {
		return v.Bytes()
	}
	return nil
}

func formatNode(fset *token.FileSet, node ast.Node) *bytes.Buffer {
	buf := new(bytes.Buffer)
	if err := format.Node(buf, fset, node); err != nil {
		return nil
	}
	return buf
}
