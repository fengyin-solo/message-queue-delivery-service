package service

import "testing"

func TestRecord001DeliveryIsolation(t *testing.T) {
	report := RunRecord001Scenario()
	if report.StoredItem != "first-001" {
		t.Errorf("saved packet changed after the next request: %s", report.StoredItem)
	}
	if report.ResidualCalls != 0 {
		t.Errorf("canceled dispatch still called downstream: %d", report.ResidualCalls)
	}
	if report.SideEffects != 1 {
		t.Errorf("business rejection was retried as a side effect: %d", report.SideEffects)
	}
	if report.FinalState != "delivered" {
		t.Errorf("older attempt overwrote final state: %s", report.FinalState)
	}
}
