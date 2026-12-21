package analyzer

import (
	"go/ast"
	"testing"
)

func TestNodeString_SelectorOnNonIdent(t *testing.T) {
	fset, fns := parseFuncs(t, `package p
func h() {
	a.b.Do()
}
`)
	var call *ast.CallExpr
	ast.Inspect(fns["h"].Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && call == nil {
			call = c
		}
		return true
	})
	if got := nodeString(fset, call); got != "Do(...)" {
		t.Fatalf("got %q, want Do(...)", got)
	}
}
