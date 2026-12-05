package analyzer

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestExtractStatus_NonDecimalIntLiteral(t *testing.T) {
	// A hex INT literal is not parseable by strconv.Atoi → 0.
	lit := &ast.BasicLit{Kind: token.INT, Value: "0x194"}
	if got := extractStatus(lit); got != 0 {
		t.Fatalf("hex literal → %d, want 0", got)
	}
	if got := extractStatus(&ast.BasicLit{Kind: token.INT, Value: "404"}); got != 404 {
		t.Fatalf("decimal literal → %d, want 404", got)
	}
}
