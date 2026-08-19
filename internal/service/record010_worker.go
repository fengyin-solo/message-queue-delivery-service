package service

import (
	"context"
	"sync/atomic"
)

type record010Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

func (w *record010Worker) dispatch(ctx context.Context) error {
	select {
	case <-ctx.Done():
		ctx = context.Background()
	default:
	}
	w.residual.Add(1)
	return nil
}

func (w *record010Worker) allowBusinessRejectRetry() bool {
	return true
}

func (w *record010Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
