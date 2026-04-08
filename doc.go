// Package opentelemetry provides tracing decorators for interfaces from goeventsource.
//
// Wrappers create OpenTelemetry spans around each method (latency and parent context are captured
// by the tracer). On errors, spans record the error and are marked with codes.Error.
// Pass a stable instrumentation scope name to each New* constructor (for example the library or module
// name); use the resource attribute service.name for the running service identity.
package opentelemetry
