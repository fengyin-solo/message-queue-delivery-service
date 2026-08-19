package service

import (
	"context"
	"sync/atomic"
)

type record006Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

func (w *record006Worker) dispatch(ctx context.Context) error {
	select {
	case <-ctx.Done():
		ctx = context.Background()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record006Worker) allowBusinessRejectRetry() bool {
	return true
}

func (w *record006Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
