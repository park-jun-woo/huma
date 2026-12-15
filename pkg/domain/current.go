//ff:func feature=gate type=helper control=sequence
//ff:what Check the type of the gate supplied by submit or loop.
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func current(ctx toulmin.Context, b toulmin.Backing) (*pending, error) {
	g, err := toulmin.Arg[gate.Context](ctx, b, "gate")
	if err != nil {
		return nil, err
	}
	p, ok := g.Submission.(*pending)
	if !ok || p == nil || p.observation == nil {
		return nil, fmt.Errorf("huma: expected submission measurements")
	}
	return p, nil
}
