//ff:func feature=gate type=helper control=selection
//ff:what Render only the counter selected by the TANGDOWN graph, including the final retry policy.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/quest"
)

func (o *Observation) Report(id string) (quest.Verdict, error) {
	ep := &o.sub.Endpoint
	switch id {
	case "":
		return passVerdict(o.cri, o.depth, o.source, o.branches), nil
	case "oracle":
		return noOracleVerdict(ep, o.cov, len(o.branches)), nil
	case "depth-limit":
		return boundaryReviewVerdict(ep, o.branches, 100), nil
	case "runtime-limit":
		return boundaryReviewVerdict(ep, uncoveredBranches(o.branches, o.cov), o.cov.Percent), nil
	case "static-limit":
		return boundaryReviewVerdict(ep, o.static.Missing, o.static.Percent), nil
	case "depth":
		return assertionFailure(ep, o.cri, o.depth), nil
	case "runtime":
		return coverageFailure(ep, o.branches, uncoveredBranches(o.branches, o.cov), o.cov.Percent, o.previous), nil
	case "static":
		return coverageFailure(ep, o.branches, o.static.Missing, o.static.Percent, o.previous), nil
	case "required":
		return gateVerdict(o.cfg, o.cri, ep, o.branches, o.depth, o.source), nil
	default:
		return quest.Verdict{}, fmt.Errorf("huma: unknown finding %q", id)
	}
}
