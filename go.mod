module github.com/goeventsource/opentelemetry

go 1.26

require (
	github.com/goeventsource/goeventsource v0.0.0
	github.com/google/uuid v1.6.0
	go.opentelemetry.io/otel v1.42.0
	go.opentelemetry.io/otel/sdk v1.42.0
	go.opentelemetry.io/otel/trace v1.42.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.3 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel/metric v1.42.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
)

// Local layout under new_org/; remove after tagged releases. CI overrides paths via go mod edit.
replace github.com/goeventsource/goeventsource v0.0.0 => ../goeventsource
