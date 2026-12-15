//ff:func feature=gate type=helper control=sequence
//ff:what Share the live server lifecycle between legacy and generated entry points.
package humaquest

import (
	"fmt"
	"io"

	"github.com/park-jun-woo/huma/internal/config"
	"github.com/park-jun-woo/reins/pkg/gate"
)

func LiveCover(def gate.Definition, sessionPath, outPath, model string, maxItems int, measureOnly bool, w io.Writer) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loop needs a manifest with testing.server: %w", err)
	}
	// Generation is on by default; --measure-only reverts to measuring
	// existing .hurl with no LLM.
	gen := !measureOnly
	// Phase 010 §4 C1: one-line startup log (target session / mode / model)
	// so the unattended generate loop announces its disk-writing intent.
	mode := "measure-only"
	if gen {
		mode = "generate"
	}
	fmt.Fprintf(w, "loop: session=%s mode=%s model=%s\n", sessionPath, mode, model)
	backend, err := buildBackend(gen, model)
	if err != nil {
		return err
	}
	// Phase 009: resolve the dynamic test variables (token/fixtures) once,
	// before the loop, and load them into the probe's extraVars. Measure
	// merges them over cfg.HurlVariables, so both manual and generate
	// endpoint runs get {{token}} injected.
	lp := newLiveProbe(cfg)
	lp.extraVars = setupVars(lp.adapter, cfg, w)
	return runCover(def, lp, backend, maxItems, sessionPath, outPath, w)
}
