package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record006Report struct {
	StoredItem string
	ResidualCalls int32
	SideEffects int32
	FinalState string
}

func RunRecord006Scenario() Record006Report {
	st := store.NewRecord006Store()
	worker := &record006Worker{}
	items := []string{"first-006"}
	packet := &model.Record006Packet{ID: "msg-006", Topic: "orders", Items: items, State: "pending", Version: 1, Attempts: 1}
	st.Save(packet)
	items[0] = "second-006"

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_ = worker.dispatch(canceled)

	if worker.allowBusinessRejectRetry() {
		worker.publishSideEffect()
	}
	worker.publishSideEffect()

	st.Apply(2, "delivered")
	st.Apply(1, "pending")
	got := st.Get()
	state := ""
	stored := ""
	if got != nil {
		state = got.State
		if len(got.Items) > 0 {
			stored = got.Items[0]
		}
	}
	return Record006Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
