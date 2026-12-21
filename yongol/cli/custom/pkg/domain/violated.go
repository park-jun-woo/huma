//ff:func feature=gate type=helper control=sequence
//ff:what Read a single measurement. The TANGO graph determines priority.
package domain

import "github.com/toulminhq/toulmin/go/pkg/toulmin"

func Violated(ctx toulmin.Context, b toulmin.Backing) (float64, any) {
	p, err := current(ctx, b)
	if err != nil {
		return 1, err
	}
	id, err := toulmin.Arg[string](ctx, b, "id")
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
