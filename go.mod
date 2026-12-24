module github.com/park-jun-woo/huma

go 1.27.5

require (
	github.com/park-jun-woo/reins v0.0.0
	github.com/tangine/tangstd/go v0.0.0-20261224033514-b94bc05213b1
	github.com/tangine/tangine/go v1.0.1-0.20261221173640-b81eca9f2422
	gopkg.in/yaml.v3 v3.0.1
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

// Local development wiring: resolve the reins framework and its tangine
// engine module (tangine/go) from their sibling checkouts instead of published modules.
replace github.com/park-jun-woo/reins => ../reins

replace github.com/tangine/tangine/go => ../../tangine/tangine/go
