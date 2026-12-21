//ff:func feature=gate type=test control=iteration dimension=1
//ff:what Compare independent observations and their feedback with the original Huma evaluator.
package humaquest

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/hurlcheck"
	"github.com/park-jun-woo/huma/yongol/cli/custom/pkg/internal/scanner"
	"github.com/park-jun-woo/reins/pkg/gate"
	"github.com/park-jun-woo/reins/pkg/quest"
)

func TestObservation(t *testing.T) {
	t.Chdir(t.TempDir())
	ep := scanner.Endpoint{Method: "GET", Path: "/things", Source: "thing.go", Responses: []byte(`[{"status":200,"line":6}]`)}
	for _, test := range []struct {
		id           string
		grade, tries int
		percent      float64
	}{
		{"depth", 1, 0, 100}, {"depth-limit", 1, quest.MaxTries - 1, 100}, {"runtime", 3, 0, 30}, {"runtime-limit", 3, quest.MaxTries - 1, 30}, {"", 3, 0, 100},
	} {
		t.Run("finding-"+test.id, func(t *testing.T) {
			line := 6
			if test.percent < 100 {
				line = 2
			}
			ground, err := coverageGround(covWith(10, test.percent, line))
			if err != nil {
				t.Fatal(err)
			}

			ctx := gate.Context{Item: &quest.Item{Tries: test.tries}, Grounds: map[string]string{"coverage": ground}, Submission: &hurlInfo{Endpoint: ep, Entries: []hurlcheck.HurlEntry{{Status: 200, Grade: test.grade}}}}
			o, err := Observe(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if test.id != "" {
				hit, err := o.Violation(test.id)
				if !hit || err != nil {
					t.Fatalf("%s inactive: %v", test.id, err)
				}
			}
			got, err := o.Report(test.id)
			want := humaDef{}.Evaluate(ctx)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v (%v), want %+v", got, err, want)
			}
		})
	}
}
