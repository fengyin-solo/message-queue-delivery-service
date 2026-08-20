package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record010Report struct {
	StoredItem    string
	ResidualCalls int32
	SideEffects   int32
	FinalState    string
}

func RunRecord010Scenario() Record010Report {
	st := store.NewRecord010Store()
	worker := &record010Worker{}
	items := []string{"first-010"}
	packet := newRecord010Packet(items)
	st.Save(packet)
	items[0] = "second-010"

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_ = worker.dispatch(canceled)

	if worker.allowBusinessRejectRetry() {
		worker.publishSideEffect()
	}
	worker.publishSideEffect()

	st.Apply(2, "delivered")
	st.Apply(1, "pending")
	return captureRecord010Report(st, worker)
}

func newRecord010Packet(items []string) *model.Record010Packet {
	return &model.Record010Packet{
		ID:       "msg-010",
		Topic:    "orders",
		Items:    append([]string(nil), items...),
		State:    "pending",
		Version:  1,
		Attempts: 1,
	}
}

func captureRecord010Report(st *store.Record010Store, worker *record010Worker) Record010Report {
	got := st.Get()
	state := ""
	stored := ""
	if got != nil {
		state = got.State
		if len(got.Items) > 0 {
			stored = got.Items[0]
		}
	}
	return Record010Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
