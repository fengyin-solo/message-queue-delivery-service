package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record007Report struct {
	StoredItem    string
	ResidualCalls int32
	SideEffects   int32
	FinalState    string
}

func RunRecord007Scenario() Record007Report {
	st := store.NewRecord007Store()
	worker := &record007Worker{}
	items := []string{"first-007"}
	packet := newRecord007Packet(items)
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
	return captureRecord007Report(st, worker)
}

func newRecord007Packet(items []string) *model.Record007Packet {
	return &model.Record007Packet{
		ID:       "msg-007",
		Topic:    "orders",
		Items:    append([]string(nil), items...),
		State:    "pending",
		Version:  1,
		Attempts: 1,
	}
}

func captureRecord007Report(st *store.Record007Store, worker *record007Worker) Record007Report {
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
