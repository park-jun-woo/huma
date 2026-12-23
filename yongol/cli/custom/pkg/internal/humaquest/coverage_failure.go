//ff:func feature=gate type=helper control=sequence
//ff:what Render a retryable C-03 finding.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/analyzer"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/scanner"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func coverageFailure(ep *scanner.Endpoint, branches, uncovered []analyzer.ResponseBranch, pct, prev float64) quest.Verdict {
	return quest.Verdict{
		Outcome:   quest.OutFail,
		RootCause: "C-03",
		Facts: []quest.Fact{{
			Rule:     "C-03",
			Where:    ep.Method + " " + ep.Path,
			Expected: fmt.Sprintf("all %d client branch(es) covered", len(branches)),
			Actual:   fmt.Sprintf("coverage %.0f%% (prev %.0f%%), uncovered: %s", pct, prev, formatBranches(uncovered)),
		}},
		Feedback: improveFeedback(uncovered, pct, prev),
	}
}
