//ff:func feature=gate type=helper control=sequence
//ff:what Read a single measurement. The TANGDOWN graph determines priority.
package domain

import "github.com/tangine/tangine/go/pkg/tangine"

func Violated(ctx tangine.Context, b tangine.Backing) (float64, any) {
	p, err := current(ctx, b)
	if err != nil {
		return 1, err
	}
	id, err := tangine.Arg[string](ctx, b, "id")
	if err != nil {
		return 1, err
	}
	hit, err := p.observation.Violation(id)
	if err != nil {
		return 1, err
	}
	if hit {
		return 1, id
	}
	return -1, nil
}
