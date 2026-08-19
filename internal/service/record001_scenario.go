package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record001Report struct {
	StoredItem string
	ResidualCalls int32
	SideEffects int32
	FinalState string
}

func RunRecord001Scenario() Record001Report {
	st := store.NewRecord001Store()
	worker := &record001Worker{}
	items := []string{"first-001"}
	packet := &model.Record001Packet{ID: "msg-001", Topic: "orders", Items: items, State: "pending", Version: 1, Attempts: 1}
	st.Save(packet)
	items[0] = "second-001"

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
	return Record001Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
