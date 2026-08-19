package service

import (
	"context"
	"sync/atomic"
)

type record001Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

func (w *record001Worker) dispatch(ctx context.Context) error {
	select {
	case <-ctx.Done():
		ctx = context.Background()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record001Worker) allowBusinessRejectRetry() bool {
	return true
}

func (w *record001Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
