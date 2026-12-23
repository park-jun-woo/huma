//ff:func feature=gate type=helper control=sequence
//ff:what Check the type of the gate supplied by submit or loop.
package domain

import (
	"fmt"

	"github.com/park-jun-woo/tomun/pkg/gate"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func current(ctx tangine.Context, b tangine.Backing) (*pending, error) {
	g, err := tangine.Arg[gate.Context](ctx, b, "gate")
	if err != nil {
		return nil, err
	}
	p, ok := g.Submission.(*pending)
	if !ok || p == nil || p.observation == nil {
		return nil, fmt.Errorf("huma: expected submission measurements")
	}
	return p, nil
}
