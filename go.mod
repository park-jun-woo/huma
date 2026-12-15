module github.com/park-jun-woo/huma

go 1.27.4

require (
	github.com/park-jun-woo/reins v0.0.0
	github.com/spf13/cobra v1.10.2
	github.com/toulminhq/toulmin/go v0.10.1-0.20261214151855-84f7dc320058
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/park-jun-woo/toulmin v0.3.1-0.20260704132534-cd74055e172c // indirect
	github.com/park-jun-woo/toulmin/go v0.10.1-0.20261205145830-5391137e1b74 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

// Local development wiring: resolve the reins framework and its toulmin
// engine module (toulmin/go) from their sibling checkouts instead of published modules.
replace github.com/park-jun-woo/reins => ../reins

replace github.com/toulminhq/toulmin/go => ../../toulminhq/toulmin/go
