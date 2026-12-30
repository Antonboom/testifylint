package analysisutil

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
)

// NodeString is a more powerful analogue of types.ExprString.
// Returns an empty string if the AST node is invalid.
func NodeString(fset *token.FileSet, node ast.Node) string {
	if v := formatNode(fset, node); v != nil {
		return v.String()
	}
	return ""
}

// NodeBytes works like NodeString but returns a byte slice.
// Returns nil if the AST node is invalid.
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
