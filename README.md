# opentelemetry

**Cross-cutting plugin** for [goeventsource](https://github.com/goeventsource/goeventsource): thin **decorators** that wrap `goeventsource.Store`, `goeventsource.Repository`, `goeventsource.Snapshotter`, `goeventsource.Projector`, and related interfaces with **OpenTelemetry** spans. Your domain and storage code stay unchanged; you compose this module **around** an existing implementation (`inmemory`, `pgx`, or your own).

## Install

```bash
go get github.com/goeventsource/opentelemetry@latest
```

Configure a `TracerProvider` in your process the usual OTel way (`otel.SetTracerProvider(...)`). This library only creates spans; it does not export telemetry by itself.

## What this module does (and does not)

| Does | Does not |
|------|----------|
| Start/end spans on interface methods | Define business metrics |
| Record errors on spans with attributes | Replace your logging |
| Let you name the tracer per instance (`"checkout-service"`) | Know which backend you wrapped |

Implementation files are **generated with [gowrap](https://github.com/hexdigest/gowrap)** from templates in [`templates/`](templates/). Regenerate after interface changes—see `Makefile` and `//go:generate` in the `.go` files. **Do not hand-edit** the generated bodies.

## Quick start: wrap a repository

```go
package main

import (
	"github.com/goeventsource/goeventsource"
	otes "github.com/goeventsource/opentelemetry"
)

func tracedRepo[K goeventsource.ID, V goeventsource.Root[K]](base goeventsource.Repository[K, V]) goeventsource.Repository[K, V] {
	// Use a stable service or subsystem name for the tracer.
	return otes.NewRepository(base, "order-api")
}
```

Same pattern for other boundaries:

```go
store := otes.NewStore(baseStore, "order-api")
snap := otes.NewSnapshotter(baseSnapshotter, "order-api")
proj := otes.NewProjector(baseProjector, "order-api")
```

## Composition order

Build **storage first**, then **wrap** with telemetry so outer spans include the full call into the store:

```text
HTTP handler → application → otes.NewRepository(repo) → pgx.Repository → ...
```

If you also use middleware that starts spans, avoid double-instrumenting the same layer; one span per logical operation is enough.

## Regenerating code

From this module’s root:

```bash
go generate ./...
# or use the Makefile targets if you maintain custom gowrap flags
```

## Tests

```bash
go test ./...
```

## Dependency on unpublished `goeventsource`

Add a `replace` directive or work under [`new_org/`](../README.md) with `go.work` until the core module is published.
