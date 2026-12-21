package analyzer

import (
	"go/ast"
	"testing"
)

func TestBuildArgMap_NilParams(t *testing.T) {
	fd := &ast.FuncDecl{Name: ast.NewIdent("f"), Type: &ast.FuncType{}}
	m := buildArgMap(fd, &ast.CallExpr{Fun: ast.NewIdent("f")})
	if len(m) != 0 {
		t.Fatalf("nil params → empty map, got %v", m)
	}
}

func TestBuildArgMap_FewerArgsThanParams(t *testing.T) {
	_, fns := parseFuncs(t, `package p
func respond(status int, code int) {}
func caller() { respond(404) }
`)
	call := firstCall(fns["caller"], "respond")
	m := buildArgMap(fns["respond"], call)
	if len(m) != 1 || m["status"] != 404 {
		t.Fatalf("got %v, want map[status:404]", m)
	}
}
