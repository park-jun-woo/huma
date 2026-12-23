//ff:func feature=gate type=test control=sequence
//ff:what Never apply or export a judgment if the TANGDOWN iteration failed.
package humaquest

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func TestLiveDefinition(t *testing.T) {
	dir := t.TempDir()
	path := seedCoverSession(t, dir, coverEP("a"))
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("judge interrupted")
	def := LiveDefinition{Definition: &fakeDef{}, Judge: func(g gate.Context) (quest.Verdict, error) {
		if g.Grounds["coverage"] == "" {
			t.Fatal("coverage missing at judgment")
		}
		return quest.Verdict{}, stop
	}}
	probe := &fakeProbe{cov: covWith(10, 90, 2)}
	out := filepath.Join(dir, "out.jsonl")
	if err := runCover(def, probe, nil, 1, path, out, io.Discard); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) || countLines(t, out) != 0 || probe.downCalls != 1 {
		t.Fatalf("session changed or teardown lost: %v", err)
	}
}
