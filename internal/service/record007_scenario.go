package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record007Report struct {
	StoredItem string
	ResidualCalls int32
	SideEffects int32
	FinalState string
}

func RunRecord007Scenario() Record007Report {
	st := store.NewRecord007Store()
	worker := &record007Worker{}
	items := []string{"first-007"}
	packet := &model.Record007Packet{ID: "msg-007", Topic: "orders", Items: items, State: "pending", Version: 1, Attempts: 1}
	st.Save(packet)
	items[0] = "second-007"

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
	return Record007Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
