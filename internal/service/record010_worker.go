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
	// 投递被取消时不再往下游打，避免残留调用污染审计记录。
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	w.residual.Add(1)
	return nil
}

// 业务级拒绝属于永久失败，不应作为副作用重试，否则审计里会同时留下多次结果。
func (w *record010Worker) allowBusinessRejectRetry() bool {
	return false
}

func (w *record010Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
