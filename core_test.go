package main

import "testing"

func TestDemoPlan(t *testing.T) {
	res, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 4 || res.Items[0].Status != "contested_s" || res.Items[3].Status != "aligned_s" {
		t.Fatalf("unexpected demo: %+v", res)
	}
	found := false
	for _, w := range res.Warnings {
		if w == "children_professional" {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings: %v", res.Warnings)
	}
}
func TestSortedByPriority(t *testing.T) {
	res, _ := Analyze(Input{Participants: 2, SessionsPlanned: 2, Topics: []Topic{{"Low", 1, 90}, {"High", 5, 90}}})
	if res.Items[0].Title != "High" {
		t.Fatalf("order: %+v", res.Items)
	}
}
func TestEmptyTopicsError(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("expected error")
	}
}
func TestOneParticipantWarns(t *testing.T) {
	res, _ := Analyze(Input{Participants: 1, SessionsPlanned: 1, Topics: []Topic{{"A", 3, 80}}})
	found := false
	for _, w := range res.Warnings {
		if w == "one_participant" {
			found = true
		}
	}
	if !found {
		t.Fatalf("warnings: %v", res.Warnings)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	res, _ := Analyze(DemoInput())
	if GraficoSVG(res) != GraficoSVG(res) {
		t.Fatal("grafico not deterministic")
	}
}
