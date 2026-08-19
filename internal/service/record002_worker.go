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
		ctx = context.Background()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record002Worker) allowBusinessRejectRetry() bool {
	return true
}

func (w *record002Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
