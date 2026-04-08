package opentelemetry_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/goeventsource/goeventsource"

	. "github.com/goeventsource/opentelemetry"
)

type stubStore[K goeventsource.ID] struct{}

func (stubStore[K]) Append(context.Context, ...goeventsource.Event) error {
	return errors.New("append failed")
}

func (stubStore[K]) Stream(context.Context, K, goeventsource.StoreStreamFilter) (goeventsource.Events, error) {
	return nil, nil
}

func TestStore_Append_errorSpanStatus(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	var base stubStore[uuid.UUID]
	s := NewStore(base, "test-scope")
	_ = s.Append(context.Background())

	spans := rec.Ended()
	if len(spans) != 1 {
		t.Fatalf("ended spans: got %d want 1", len(spans))
	}
	if got := spans[0].Name(); got != "goeventsource.Store.Append" {
		t.Fatalf("span name: got %q", got)
	}
	if spans[0].Status().Code != codes.Error {
		t.Fatalf("span status: got %v want Error", spans[0].Status().Code)
	}
}
