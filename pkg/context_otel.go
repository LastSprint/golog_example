package pkg

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

func CtxGetTraceID(ctx context.Context) string {
	return trace.SpanContextFromContext(ctx).TraceID().String()
}


