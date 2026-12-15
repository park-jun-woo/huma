//ff:func feature=gate type=helper control=selection
//ff:what Return an independent measurement for one named TANGO counter.
package humaquest

import (
	"fmt"
	"strings"
)

func (o *Observation) Violation(id string) (bool, error) {
	kind, boundary := strings.CutSuffix(id, "-limit")
	switch kind {
	case "oracle":
		return o.cri == 0, nil
	case "depth":
		return o.depth < o.cri && (!boundary || boundaryNoReason(o.ctx, &o.sub.Endpoint, o.branches)), nil
	case "runtime":
		return o.cri == 2 && o.cov != nil && o.cov.Total > 0 && (!boundary || boundaryNoReason(o.ctx, &o.sub.Endpoint, uncoveredBranches(o.branches, o.cov))), nil
	case "static":
		return o.cri == 1 && o.static != nil && o.static.Total > 0 && len(o.static.Missing) > 0 && (!boundary || boundaryNoReason(o.ctx, &o.sub.Endpoint, o.static.Missing)), nil
	case "required":
		return o.cri < resolveGate(o.cfg, o.cri), nil
	default:
		return false, fmt.Errorf("huma: unknown measurement %q", id)
	}
}
