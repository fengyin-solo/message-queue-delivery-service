package service

import (
	"context"

	"mq/internal/model"
	"mq/internal/store"
)

type Record009Report struct {
	StoredItem    string
	ResidualCalls int32
	SideEffects   int32
	FinalState    string
}

func RunRecord009Scenario() Record009Report {
	st := store.NewRecord009Store()
	worker := &record009Worker{}
	items := []string{"first-009"}
	packet := newRecord009Packet(items)
	st.Save(packet)
	items[0] = "second-009"

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_ = worker.dispatch(canceled)

	if worker.allowBusinessRejectRetry() {
		worker.publishSideEffect()
	}
	worker.publishSideEffect()

	st.Apply(2, "delivered")
	st.Apply(1, "pending")
	return captureRecord009Report(st, worker)
}

func newRecord009Packet(items []string) *model.Record009Packet {
	return &model.Record009Packet{
		ID:       "msg-009",
		Topic:    "orders",
		Items:    append([]string(nil), items...),
		State:    "pending",
		Version:  1,
		Attempts: 1,
	}
}

func captureRecord009Report(st *store.Record009Store, worker *record009Worker) Record009Report {
	got := st.Get()
	state := ""
	stored := ""
	if got != nil {
		state = got.State
		if len(got.Items) > 0 {
			stored = got.Items[0]
		}
	}
	return Record009Report{StoredItem: stored, ResidualCalls: worker.residual.Load(), SideEffects: worker.sideEffects.Load(), FinalState: state}
}
