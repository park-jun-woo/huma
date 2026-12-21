// Test-only reference for comparing the TANGDOWN findings with the original CRI model.
package humaquest

import (
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func (humaDef) Evaluate(ctx gate.Context) quest.Verdict {
	o, err := Observe(ctx)
	if err != nil {
		return unverifiedVerdict("submission", "a decoded *hurlInfo submission", "missing or wrongly-typed submission", "internal: no hurl submission to evaluate")
	}
	return verdictFromCRI(ctx, o.cfg, o.cri, &o.sub.Endpoint, o.sub, o.branches, o.cov, o.source, o.depth, o.previous)
}
