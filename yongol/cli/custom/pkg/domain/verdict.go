//ff:func feature=gate type=helper control=sequence
//ff:what Render the active finding without rerunning the submission case.
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Verdict(ctx toulmin.Context, b toulmin.Backing) error {
	p, err := current(ctx, b)
	if err != nil {
		return err
	}
	result, err := toulmin.Arg[map[string]any](ctx, b, "result")
	if err != nil {
		return err
	}
	rows, ok := result["results"].([]toulmin.EvalResult)
	if !ok || len(rows) != 1 || len(rows[0].Trace) == 0 {
		return fmt.Errorf("huma: expected one traced submission warrant")
	}
	id, err := activeFinding(rows[0])
	if err != nil {
		return err
	}
	v, err := p.observation.Report(id)
	if err != nil {
		return err
	}
	if (rows[0].Verdict > 0) != (v.Outcome == quest.OutPass) {
		return fmt.Errorf("huma: inconsistent submission judgment")
	}
	return b.Set(ctx, "verdict", v)
}
