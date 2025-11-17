package pkg

import (
	"context"
	"fmt"
	"log/slog"
)

type FilteringJSONHandler struct {
	slog.Handler

	modulesWhiteList []string
}

func (f *FilteringJSONHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return f.Handler.Enabled(ctx, level)
}

func (f *FilteringJSONHandler) Handle(ctx context.Context, record slog.Record) error {
	record.Attrs(func(attr slog.Attr) bool {
		fmt.Println(attr.Key, attr.Value)
		return true
	})
	return f.Handler.Handle(ctx, record)
}

func (f *FilteringJSONHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &FilteringJSONHandler{Handler: f.Handler.WithAttrs(attrs)}
}

func (f *FilteringJSONHandler) WithGroup(name string) slog.Handler {
	return &FilteringJSONHandler{Handler: f.Handler.WithGroup(name)}
}
