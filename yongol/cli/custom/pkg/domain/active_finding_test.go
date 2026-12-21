//ff:func feature=gate type=test control=sequence
//ff:what Only the surviving rule can supply the result, malformed trace data is rejected.
package domain

import (
	"errors"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestActiveFinding(t *testing.T) {
	hit := tangine.TraceEntry{Role: "counter", Activated: true, Evidence: "depth-limit"}
	excluded := tangine.TraceEntry{Role: "counter", Activated: true, Excluded: true, Evidence: "depth"}
	inactive := tangine.TraceEntry{Role: "counter", Evidence: "runtime"}
	id, err := activeFinding(tangine.EvalResult{Trace: []tangine.TraceEntry{excluded, inactive, hit}})
	if err != nil || id != "depth-limit" {
		t.Fatalf("finding=%q err=%v", id, err)
	}
	if _, err := activeFinding(tangine.EvalResult{Trace: []tangine.TraceEntry{hit, hit}}); err == nil {
		t.Fatal("accepted two counters")
	}
	bad := errors.New("measurement failed")
	hit.Evidence = bad
	if _, err := activeFinding(tangine.EvalResult{Trace: []tangine.TraceEntry{hit}}); !errors.Is(err, bad) {
		t.Fatal(err)
	}
}
