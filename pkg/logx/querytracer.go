package logx

import (
	"context"
	"github.com/jackc/pgx/v5"
)

func NewQueryTracer() pgx.QueryTracer {
	return &queryTracerImpl{}
}

type queryTracerImpl struct {
}

func (tracer *queryTracerImpl) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData) context.Context {
	Debugf("pgx: %v - %v", data.SQL, data.Args)
	return ctx
}

func (tracer *queryTracerImpl) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {
}
