package analysisutil

import (
	"go/ast"
	"go/types"
)

// ObjectOf works in context of Golang package and returns types.Object for the given object's package and name.
// The search is based on the provided package and its dependencies (imports).
// Returns nil if the object is not found.
func ObjectOf(pkg *types.Package, objPkg, objName string) types.Object {
	if pkg.Path() == objPkg {
		return pkg.Scope().Lookup(objName)
	}

	for _, i := range pkg.Imports() {
		if trimVendor(i.Path()) == objPkg {
			return i.Scope().Lookup(objName)
		}
	}
	return nil
}

// ObjectOfDependency also searches transitive imports.
func ObjectOfDependency(pkg *types.Package, objPkg, objName string) types.Object {
	seen := make(map[*types.Package]bool)
	work := []*types.Package{pkg}
	for len(work) > 0 {
		pkg, work = work[0], work[1:]
		if seen[pkg] {
			continue
		}
		seen[pkg] = true
		if trimVendor(pkg.Path()) == objPkg {
			return pkg.Scope().Lookup(objName)
		}
		work = append(work, pkg.Imports()...)
	}
	return nil
}

// IsObj returns true if expression is identifier which notes to given types.Object.
// Useful in combination with types.Universe objects.
func IsObj(typesInfo *types.Info, expr ast.Expr, expected types.Object) bool {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}

	obj := typesInfo.ObjectOf(id)
	return obj == expected
}
