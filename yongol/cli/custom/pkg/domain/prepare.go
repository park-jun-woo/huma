//ff:func feature=gate type=helper control=sequence
//ff:what Take measurements after preparation, retaining exempt or missing submission results.
package domain

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func (d definition) Prepare(s *quest.Session, it *quest.Item, raw []byte, auto bool) (gate.Context, *quest.Verdict, error) {
	g, short, err := d.Definition.Prepare(s, it, raw, auto)
	if err != nil || short != nil {
		return g, short, err
	}
	o, err := humaquest.Observe(g)
	if err != nil {
		return g, nil, err
	}
	g.Submission = &pending{observation: o}
	return g, nil, nil
}
