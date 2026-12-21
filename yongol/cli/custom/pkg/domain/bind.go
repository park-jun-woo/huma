//ff:func feature=gate type=helper control=sequence
//ff:what Attach the Huma measurement provider to the reins commands.
package domain

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/toulminhq/toulmin/go/pkg/toulmin"
)

func Bind(ctx toulmin.Context, b toulmin.Backing) error {
	if err := b.Set(ctx, "def", definition{humaquest.Def()}); err != nil {
		return err
	}
	return b.Set(ctx, "opts", nil)
}
