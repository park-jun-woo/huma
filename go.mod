module github.com/park-jun-woo/huma

go 1.27.5

require (
	github.com/park-jun-woo/tomun v0.4.1
	github.com/tangine/tangstd/go v0.0.0-20261221173745-a0e08a177c4f
	github.com/tangine/tangine/go v1.0.1-0.20261221173640-b81eca9f2422
	gopkg.in/yaml.v3 v3.0.1
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect

// Local development wiring: resolve the tomun framework and its tangine
// engine module (tangine/go) from their sibling checkouts instead of published modules.
replace github.com/park-jun-woo/tomun => ../tomun

replace github.com/tangine/tangine/go => ../../tangine/tangine/go
