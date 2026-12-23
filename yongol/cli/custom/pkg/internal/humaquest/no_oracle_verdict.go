//ff:func feature=gate type=helper control=sequence
//ff:what Render an unverified result when no independent oracle is available.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/adapter"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/scanner"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func noOracleVerdict(ep *scanner.Endpoint, cov *adapter.CoverageResult, count int) quest.Verdict {
	return unverifiedVerdict(
		ep.Method+" "+ep.Path,
		"an independent oracle (source link or instrumented server) and >=1 client branch",
		fmt.Sprintf("source=%q, runtime-instrumented=%t, client branches=%d", ep.Source, cov != nil && cov.Total > 0, count),
		"UNVERIFIED: no independent oracle. fix: huma scan <openapi> <root> OR set testing.server (+ instrumented build).",
	)
}
