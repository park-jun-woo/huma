//ff:func feature=gate type=helper control=sequence
//ff:what Render a retryable C-03 finding.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/scanner"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func assertionFailure(ep *scanner.Endpoint, cri, effective int) quest.Verdict {
	return quest.Verdict{
		Outcome:   quest.OutFail,
		RootCause: "C-03",
		Facts: []quest.Fact{{
			Rule:     "C-03",
			Where:    ep.Method + " " + ep.Path,
			Expected: "assertion depth A=3 (status + body shape + invariants)",
			Actual:   fmt.Sprintf("A=%d caps CRI to %d (staged %d) — status only, no body/invariant assertions", effective, effective, cri),
		}},
		Feedback: assertionImproveFeedback(ep, cri, effective),
	}
}
