//ff:type feature=gate type=model
//ff:what One TANGDOWN judgment in progress.
package domain

import (
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/humaquest"
	"github.com/park-jun-woo/reins/pkg/quest"
)

type pending struct {
	observation *humaquest.Observation
	approved    bool
	verdict     *quest.Verdict
}
