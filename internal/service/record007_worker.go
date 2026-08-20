package service

import (
	"context"
	"sync/atomic"
)

type record007Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

func (w *record007Worker) dispatch(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record007Worker) allowBusinessRejectRetry() bool {
	return false
}

func (w *record007Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
