package service

import (
	"context"
	"sync/atomic"
)

type record008Worker struct {
	residual atomic.Int32
	sideEffects atomic.Int32
}

// dispatch forwards a message to downstream. If the surrounding transaction
// has already been canceled, the downstream call must NOT happen: a rolled-back
// transaction must never produce an outward success event. The previous logic
// swapped a canceled context for context.Background() and proceeded anyway, so
// the external system observed a success even though nothing had committed.
func (w *record008Worker) dispatch(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.residual.Add(1)
	return nil
}

// allowBusinessRejectRetry reports whether a downstream business rejection may
// be retried by re-publishing the success side effect. It must stay false: a
// rejection is not a transport failure, and re-publishing a success event
// before the final commit is exactly the duplicate audit record we want gone.
// The only legitimate side effect is the single one emitted after commit.
func (w *record008Worker) allowBusinessRejectRetry() bool {
	return false
}

func (w *record008Worker) publishSideEffect() {
	w.sideEffects.Add(1)
}
