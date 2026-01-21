package main

import (
	"log/slog"
	"net/http"
	"time"
)

type WrappedWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (ww *WrappedWriter) WriteHeader(statusCode int) {
	ww.ResponseWriter.WriteHeader(statusCode)
	ww.StatusCode = statusCode
}

func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			rl := NewRequestLogs(ctx)
			start := time.Now()

			ww := &WrappedWriter{
				ResponseWriter: w,
				StatusCode:     http.StatusOK,
			}

			next.ServeHTTP(ww, r.WithContext(rl))

			duration := time.Since(start)

			logAttr := []slog.Attr{
				slog.Duration("duration", duration),
				slog.Int("status_code", ww.StatusCode),
			}

			reqLogs := GetAttr(rl)
			logAttr = append(logAttr, reqLogs.attr...)

			if reqLogs.isErr {
				logger.LogAttrs(ctx, slog.LevelError, "canonical logs", logAttr...)
			} else {

				logger.LogAttrs(ctx, slog.LevelInfo, "canonical logs", logAttr...)
			}
		})
	}
}
