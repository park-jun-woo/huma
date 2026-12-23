//ff:func feature=gate type=helper control=sequence
//ff:what huma 퀘스트 정의(humaDef)를 gate.Definition으로 반환해 pkg/domain.Bind에 끼우는 Def() 생성자.

package humaquest

import (
	"github.com/park-jun-woo/tomun/pkg/gate"
)

// Def returns the huma quest definition to wire into pkg/domain.Bind.
func Def() gate.Definition { return humaDef{} }
