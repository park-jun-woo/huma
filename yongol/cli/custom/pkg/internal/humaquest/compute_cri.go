//ff:func feature=verify type=engine control=sequence
//ff:what Computes the staged O/D/E evidence ceiling (0..3) the runtime signal can support; the A (assertion) axis is folded in verdictFromCRI, not here.

package humaquest

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/adapter"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/analyzer"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/scanner"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

// computeCRI returns the staged O/D/E evidence ceiling (0..3), faithful to the
// bak pipeline (static→smoke→covered). It is three of the four CRI axes (§1):
// O oracle, D denominator, E execution. The fourth axis — A (assertion depth) —
// is folded on top of this ceiling in verdictFromCRI (which already receives
// aGrade), so the full CRI = min(O,D,A,E) is realized there, not here:
//
//	0 UNVERIFIED  no oracle OR no denominator — an axis is 0 (CV-1/2/3).
//	1 SCAFFOLDED  source-linked, no execution evidence (covAbsent, E low).
//	2 SMOKE       executed green, no runtime line binding (cov.Total==0, E=2).
//	3 COVERED     100% line coverage AND strict branch-line binding (E=3, §3.4).
//
// An instrumented run that is below 100% or fails binding has not reached
// COVERED; it falls back to SMOKE (2) as the honest measured tier — the caller's
// gate/IMPROVE logic decides PASS vs retry from there.
func computeCRI(ep *scanner.Endpoint, branches []analyzer.ResponseBranch, cov *adapter.CoverageResult, covPresent bool) int {
	ctx := toulmin.NewContext()
	ctx.Set("branches", len(branches))
	ctx.Set("oracle", hasOracle(ep, cov))
	if v, _ := CheckingEvidenceAvailable(ctx, nil); v <= 0 {
		return 0
	}
	ctx.Set("runtime", covPresent)
	if v, _ := CheckingExecuted(ctx, nil); v <= 0 {
		return 1
	}
	if cov == nil {
		return 2
	}
	ctx.Set("total", cov.Total)
	ctx.Set("percent", cov.Percent)
	ctx.Set("bound", branchBindingOK(ep, branches, cov))
	if v, _ := CheckingCoverageComplete(ctx, nil); v > 0 {
		return 3
	}
	return 2
}
