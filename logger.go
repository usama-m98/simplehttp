package main

import (
	"context"
	"log/slog"
)

type ctxLoggerKey struct{}

type RequestLogs struct {
	attr  []slog.Attr
	isErr bool
}

func NewRequestLogs(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxLoggerKey{}, &RequestLogs{
		attr:  []slog.Attr{},
		isErr: false,
	})
}

func AppendAttrs(ctx context.Context, attr ...slog.Attr) {
	if rl, ok := ctx.Value(ctxLoggerKey{}).(*RequestLogs); ok {
		rl.attr = append(rl.attr, attr...)
	}
}

func GetAttr(ctx context.Context) *RequestLogs {
	if rl, ok := ctx.Value(ctxLoggerKey{}).(*RequestLogs); ok {
		return rl
	}

	return &RequestLogs{
		attr:  []slog.Attr{},
		isErr: false,
	}
}

func SetError(ctx context.Context, err error, attr ...slog.Attr) {
	if rl, ok := ctx.Value(ctxLoggerKey{}).(*RequestLogs); ok {
		rl.attr = append(rl.attr, attr...)
		rl.attr = append(rl.attr, slog.Any("err", err))
		rl.isErr = true
	}
}
