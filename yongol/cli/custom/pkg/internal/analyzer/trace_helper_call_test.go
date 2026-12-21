package analyzer

import "testing"

func TestTraceHelperCall_SkipsNonResponseShapes(t *testing.T) {
	fset, fns := parseFuncs(t, `package p
func respond(c C, status int) {
	log(status)
	c.JSON()
	c.JSON(status, nil)
	c.Status(201)
}
func handler(c C, s int) {
	respond(c, s)
}
`)
	call := firstCall(fns["handler"], "respond")
	branches := traceHelperCall(fset, "x.go", fns, "respond", call)
	// log(...) is not a selector call, c.JSON() has no args, and c.JSON(status)
	// resolves to no status (the caller passed a variable) — only c.Status(201) counts.
	if len(branches) != 1 || branches[0].Status != 201 {
		t.Fatalf("got %+v, want one 201 branch", branches)
	}
}
