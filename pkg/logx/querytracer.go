package logx

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func NewQueryTracer() pgx.QueryTracer {
	return &queryTracerImpl{}
}

type queryTracerImpl struct{}

func (tracer *queryTracerImpl) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData) context.Context {
	// store start time in context
	return context.WithValue(ctx, tracerStartKey{}, time.Now())
}

func (tracer *queryTracerImpl) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	start, _ := ctx.Value(tracerStartKey{}).(time.Time)
	dur := time.Since(start)
	if data.Err != nil {
		Errorf("pgx query error: sql=%s args=%v duration=%s err=%v", data.CommandTag, data.Err, dur, data.Err)
		return
	}
	Debugf("pgx query: tag=%s duration=%s", data.CommandTag, dur)
}

type tracerStartKey struct{}
