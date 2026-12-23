//ff:func feature=gate type=helper control=sequence
//ff:what Attach the Huma measurement provider to the tomun commands.
package domain

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func Bind(ctx tangine.Context, b tangine.Backing) error {
	if err := b.Set(ctx, "def", definition{humaquest.Def()}); err != nil {
		return err
	}
	return b.Set(ctx, "opts", nil)
}
