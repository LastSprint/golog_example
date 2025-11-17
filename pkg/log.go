package pkg

import (
	"context"
	"log/slog"
	"net/http"
	"os"
)

func InitLog() *slog.Logger {
	logger := slog.New(&FilteringJSONHandler{Handler: slog.NewJSONHandler(os.Stdout, nil)})

	return logger
}

type logKey string

const (
	logCtxKey logKey = "logCtxKey"
)

func MWAddLoggerToCtx(
	logger *slog.Logger,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := AddLoggerToCtx(r.Context(), logger)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(fn)
	}
}

func AddLoggerToCtx(ctx context.Context, log *slog.Logger) context.Context {
	return context.WithValue(ctx, logCtxKey, log)
}
