package main

import (
	"context"
	"log/slog"

	"github.com/GustavoLamb/snippetbox/internal/tracing"
)

type TraceHandler struct {
	slog.Handler
}

func NewTraceHandler(h slog.Handler) *TraceHandler {
	return &TraceHandler{Handler: h}
}

func (h *TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	if traceContext, ok := tracing.GetTraceContext(ctx); ok {
		r.AddAttrs(slog.String("traceID", traceContext.TraceId), slog.String("spanID", traceContext.SpanId))
	}

	return h.Handler.Handle(ctx, r)
}
