package router

import (
	"golog_example/pkg"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/riandyrn/otelchi"
	"go.opentelemetry.io/otel/sdk/trace"
)

type handler interface {
	GetData(w http.ResponseWriter, r *http.Request)
}

func Router(
	logger *slog.Logger,
	serverName string,
	port int,
	hndl handler,
) chi.Router {
	r := chi.NewRouter()

	r.With(middleware.Recoverer)
	r.With(middleware.RedirectSlashes)

	r.With(pkg.MWAddLoggerToCtx(logger))
	r.With(
		otelchi.Middleware(
			serverName,
			otelchi.WithRequestMethodInSpanName(true),
			otelchi.WithTracerProvider(trace.NewTracerProvider()),
		),
	)

	r.Get("/", hndl.GetData)

	return r
}
