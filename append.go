package opentelemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"

	"github.com/goeventsource/goeventsource"
)

// NewStoreAppendOpt returns a goeventsource.StoreAppendOpt that appends trace and span IDs to event metadata
// when the context carries a valid [trace.SpanContext] (see [trace.SpanContext.IsValid]).
func NewStoreAppendOpt() goeventsource.StoreAppendOpt {
	return func(ctx context.Context, md goeventsource.Metadata) goeventsource.Metadata {
		span := trace.SpanContextFromContext(ctx)
		if !span.IsValid() {
			return md
		}
		md["span_id"] = span.SpanID().String()
		md["trace_id"] = span.TraceID().String()
		return md
	}
}
