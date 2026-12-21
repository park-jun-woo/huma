module github.com/park-jun-woo/huma

go 1.27.5

require (
	github.com/park-jun-woo/reins v0.0.0
	github.com/toulminhq/tangostd/go v0.0.0-20261221133041-d4e3961afee6
	github.com/toulminhq/toulmin/go v1.0.0
	gopkg.in/yaml.v3 v3.0.1
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

// Local development wiring: resolve the reins framework and its toulmin
// engine module (toulmin/go) from their sibling checkouts instead of published modules.
replace github.com/park-jun-woo/reins => ../reins

replace github.com/toulminhq/toulmin/go => ../../toulminhq/toulmin/go
