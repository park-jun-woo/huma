//ff:func feature=gate type=helper control=sequence
//ff:what Hand the TANGO outcome back to the suspended live measurement.
package domain

import (
	"fmt"

	"github.com/park-jun-woo/reins/pkg/quest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Resolve(ctx toulmin.Context, b toulmin.Backing) error {
	p, err := current(ctx, b)
	if err != nil {
		return err
	}
	v, err := toulmin.Arg[quest.Verdict](ctx, b, "verdict")
	if err != nil {
		return err
	}
	if p.verdict != nil || p.approved != (v.Outcome == quest.OutPass) {
		return fmt.Errorf("huma: duplicate or inconsistent live judgment")
	}
	p.verdict = &v
	return nil
}
