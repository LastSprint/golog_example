package main

import (
	"context"
	"errors"
	"fmt"
	"golog_example/pkg"

	st "go.opentelemetry.io/otel/sdk/trace"
)

func main() {
	ctx := context.Background()
	tp := st.NewTracerProvider()
	pkg.SetFrameFileRootPath("golog_example")

	ctx, span := tp.Tracer("example/tracer").Start(ctx, "span_name")
	defer func() {
		span.End()
	}()

	err := a(ctx)

	fmt.Println("ERR", err)

	var typedErr *pkg.TracedError

	if !errors.As(err, &typedErr) {
		panic("couldn't cast")
	}

	fmt.Println("TraceID:", typedErr.GetTraceID())
	fmt.Println("Frame:", typedErr.GetFStackTrace())

}

func a(ctx context.Context) error {
	return b(ctx)
}

func b(ctx context.Context) error {
	return c(ctx)
}

func c(ctx context.Context) error {
	return pkg.TracedErrFromCtx(ctx, errors.New("msg"))
}
