//ff:func feature=gate type=helper control=sequence
//ff:what Measure each endpoint once, after live coverage has been attached.
package humaquest

import (
	"fmt"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/config"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/hurlcheck"
	"github.com/park-jun-woo/reins/pkg/gate"
)

func Observe(ctx gate.Context) (*Observation, error) {
	sub, ok := ctx.Submission.(*hurlInfo)
	if !ok || sub == nil {
		return nil, fmt.Errorf("huma: expected parsed Hurl submission")
	}
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{HurlDir: "hurl"}
	}
	branches, prov := responseBranches(&sub.Endpoint, cfg.Scan.Lang)
	cov, present := decodeCoverage(ctx.Grounds["coverage"])
	o := &Observation{
		ctx: ctx, sub: sub, cfg: cfg,
		branches: branches, cov: cov, source: prov.String(),
		static:   hurlcheck.CheckResponseCoverage(branches, hurlcheck.NonVacuousStatusList(sub.Entries)),
		cri:      computeCRI(&sub.Endpoint, branches, cov, present),
		depth:    staticAGrade(sub.Entries, branches),
		previous: priorCoverage(ctx.Item),
	}
	o.exemptions, _ = config.LoadUnreachable()
	return o, nil
}
