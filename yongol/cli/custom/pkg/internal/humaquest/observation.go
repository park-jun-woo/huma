//ff:type feature=gate type=model
//ff:what A single immutable snapshot for every counter in one submission.
package humaquest

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/adapter"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/analyzer"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/config"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/hurlcheck"
	"github.com/park-jun-woo/reins/pkg/gate"
)

type Observation struct {
	exemptions []config.UnreachableEntry
	ctx        gate.Context
	sub        *hurlInfo
	cfg        *config.Config
	branches   []analyzer.ResponseBranch
	cov        *adapter.CoverageResult
	static     *hurlcheck.ResponseCoverageResult
	source     string
	cri, depth int
	previous   float64
}
