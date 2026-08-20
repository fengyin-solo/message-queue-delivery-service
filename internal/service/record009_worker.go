package service

import (
	"context"
	"sync/atomic"
)

type record009Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

// dispatch 在批次上下文已取消时立即返回，不再调用下游。
// 原实现遇到 ctx.Done() 后把 ctx 重置为 context.Background() 继续执行，
// 等于让已取消批次的投递仍泄漏到下游。
func (w *record009Worker) dispatch(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	w.residual.Add(1)
	return nil
}

// allowBusinessRejectRetry 业务级拒绝（非瞬时传输错误）不应重试。
// 原实现返回 true，导致业务拒绝被当作副作用重试，污染批次隔离。
func (w *record009Worker) allowBusinessRejectRetry() bool {
	return false
}

func (w *record009Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
