//ff:func feature=gate type=helper control=sequence
//ff:what Suspend the current measurement until the graph returns a verdict.
package domain

import (
	"context"
	"fmt"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func liveJudge(c context.Context, yield func(any) error) func(gate.Context) (quest.Verdict, error) {
	return func(g gate.Context) (quest.Verdict, error) {
		if err := c.Err(); err != nil {
			return quest.Verdict{}, err
		}
		o, err := humaquest.Observe(g)
		if err != nil {
			return quest.Verdict{}, err
		}
		p := &pending{observation: o}
		g.Submission = p
		if err := yield(g); err != nil {
			return quest.Verdict{}, err
		}
		if p.verdict == nil {
			return quest.Verdict{}, fmt.Errorf("huma: live submission did not receive a verdict")
		}
		return *p.verdict, nil
	}
}
