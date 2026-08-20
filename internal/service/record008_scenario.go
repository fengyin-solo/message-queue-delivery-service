package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record008Report struct {
	StoredItem    string
	ResidualCalls int32
	SideEffects   int32
	FinalState    string
}

func RunRecord008Scenario() Record008Report {
	st := store.NewRecord008Store()
	worker := &record008Worker{}
	items := []string{"first-008"}
	packet := newRecord008Packet(items)
	st.Save(packet)
	items[0] = "second-008"

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_ = worker.dispatch(canceled)

	if worker.allowBusinessRejectRetry() {
		worker.publishSideEffect()
	}
	worker.publishSideEffect()

	st.Apply(2, "delivered")
	st.Apply(1, "pending")
	return captureRecord008Report(st, worker)
}

func newRecord008Packet(items []string) *model.Record008Packet {
	return &model.Record008Packet{
		ID:       "msg-008",
		Topic:    "orders",
		Items:    append([]string(nil), items...),
		State:    "pending",
		Version:  1,
		Attempts: 1,
	}
}

func captureRecord008Report(st *store.Record008Store, worker *record008Worker) Record008Report {
	got := st.Get()
	state := ""
	stored := ""
	if got != nil {
		state = got.State
		if len(got.Items) > 0 {
			stored = got.Items[0]
		}
	}
	return Record008Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
