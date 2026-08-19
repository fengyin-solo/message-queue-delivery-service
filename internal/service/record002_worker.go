package service

import (
	"context"
	"sync/atomic"
)

type record002Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

func (w *record002Worker) dispatch(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record002Worker) allowBusinessRejectRetry() bool {
	return false
}

func (w *record002Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
