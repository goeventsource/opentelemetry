package opentelemetry_test

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/goeventsource/goeventsource"

	. "github.com/goeventsource/opentelemetry"
)

func TestNewStoreAppendOpt(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	ctx, span := otel.Tracer("test").Start(context.Background(), "TestNewStoreAppendOpt")
	md := goeventsource.Metadata{}

	opt := NewStoreAppendOpt()
	md = opt(ctx, md)
	if got := md["trace_id"]; got != span.SpanContext().TraceID().String() {
		t.Error("trace id was not matched")
		t.Errorf("got: %s", got)
		t.Errorf("want: %s", span.SpanContext().TraceID())
	}

	if got := md["span_id"]; got != span.SpanContext().SpanID().String() {
		t.Error("span id was not matched")
		t.Errorf("got: %s", got)
		t.Errorf("want: %s", span.SpanContext().SpanID())
	}

	span.End()
}

func TestNewStoreAppendOpt_withoutValidSpan(t *testing.T) {
	opt := NewStoreAppendOpt()
	md := goeventsource.Metadata{}
	md = opt(context.Background(), md)
	if _, ok := md["trace_id"]; ok {
		t.Fatalf("expected no trace_id without a valid span context, got %q", md["trace_id"])
	}
	if _, ok := md["span_id"]; ok {
		t.Fatalf("expected no span_id without a valid span context, got %q", md["span_id"])
	}
}
