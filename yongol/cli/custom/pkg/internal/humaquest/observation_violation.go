//ff:func feature=gate type=helper control=selection
//ff:what Return an independent measurement for one named TANGDOWN counter.
package humaquest

import (
	"fmt"
	"github.com/park-jun-woo/reins/pkg/quest"
	"strings"
)

func (o *Observation) Violation(id string) (bool, error) {
	kind, _ := strings.CutSuffix(id, "-limit")
	key := o.sub.Endpoint.Method + " " + o.sub.Endpoint.Path
	switch kind {
	case "not-runtime":
		return o.cri != 2, nil
	case "not-static":
		return o.cri != 1, nil
	case "empty-static":
		return o.static == nil || o.static.Total <= 0, nil
	case "remaining":
		return o.ctx.Item == nil || o.ctx.Item.Tries+1 < quest.MaxTries, nil
	case "depth-reasons":
		return allExempt(o.branches, o.exemptions, key), nil
	case "runtime-reasons":
		return o.cov != nil && allExempt(uncoveredBranches(o.branches, o.cov), o.exemptions, key), nil
	case "static-reasons":
		return o.static != nil && allExempt(o.static.Missing, o.exemptions, key), nil
	case "oracle":
		return o.cri == 0, nil
	case "depth":
		return o.depth < o.cri, nil
	case "runtime":
		return o.cov != nil && o.cov.Total > 0, nil
	case "static":
		return o.static != nil && len(o.static.Missing) > 0, nil
	case "required":
		return o.cri < resolveGate(o.cfg, o.cri), nil
	default:
		return false, fmt.Errorf("huma: unknown measurement %q", id)
	}
}
