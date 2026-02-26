package model_test

import (
	"testing"

	"github.com/MatheusGrego/sparc-itt/data"
	"github.com/MatheusGrego/sparc-itt/model"
)

func TestGalaxyToEvents(t *testing.T) {
	g := &data.Galaxy{
		Name: "TestGalaxy",
		Bins: []data.RadialBin{
			{Radius: 1.0, Vobs: 100, Vgas: 20, Vdisk: 90, Vbulge: 10},
			{Radius: 5.0, Vobs: 150, Vgas: 15, Vdisk: 50, Vbulge: 5},
		},
	}

	events := model.GalaxyToEvents(g)

	// 2 events per bin (observed, baryonic) = 4 total
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}

	// Check source names
	if events[0].Source != "observed" {
		t.Errorf("expected source 'observed', got %q", events[0].Source)
	}
	if events[1].Source != "baryonic" {
		t.Errorf("expected source 'baryonic', got %q", events[1].Source)
	}

	// Weights for 'observed' must sum to 1.0 across all bins
	obsSum := events[0].Weight + events[2].Weight
	if obsSum < 0.999 || obsSum > 1.001 {
		t.Errorf("observed weights sum to %f, expected 1.0", obsSum)
	}

	// Weights for 'baryonic' must sum to 1.0 across all bins
	barSum := events[1].Weight + events[3].Weight
	if barSum < 0.999 || barSum > 1.001 {
		t.Errorf("baryonic weights sum to %f, expected 1.0", barSum)
	}
}

func TestGalaxyToEventsWeightsSumToOne(t *testing.T) {
	g := &data.Galaxy{
		Name: "SumTest",
		Bins: []data.RadialBin{
			{Radius: 1.0, Vobs: 100, Vgas: 30, Vdisk: 80, Vbulge: 20},
			{Radius: 3.0, Vobs: 200, Vgas: 10, Vdisk: 40, Vbulge: 5},
			{Radius: 6.0, Vobs: 180, Vgas: 5, Vdisk: 20, Vbulge: 0},
		},
	}

	events := model.GalaxyToEvents(g)
	if len(events) != 6 {
		t.Fatalf("expected 6 events, got %d", len(events))
	}

	// Sum observed weights (events 0, 2, 4)
	obsSum := 0.0
	barSum := 0.0
	for i := 0; i < len(events); i += 2 {
		obsSum += events[i].Weight
		barSum += events[i+1].Weight
	}
	if obsSum < 0.999 || obsSum > 1.001 {
		t.Errorf("observed weights sum to %f, expected ~1.0", obsSum)
	}
	if barSum < 0.999 || barSum > 1.001 {
		t.Errorf("baryonic weights sum to %f, expected ~1.0", barSum)
	}
}

func TestGalaxyToEventsOverExplainedBinsNoClamp(t *testing.T) {
	// Galaxy where disk massively over-explains Vobs (maximum disk case)
	// Old encoding would clamp fUnknown to 0 and lose the negative residual
	// New encoding has no clamping — both distributions are always valid
	g := &data.Galaxy{
		Name: "MaxDisk",
		Bins: []data.RadialBin{
			{Radius: 0.5, Vobs: 50, Vgas: 20, Vdisk: 80, Vbulge: 0},  // Vdisk >> Vobs
			{Radius: 5.0, Vobs: 100, Vgas: 10, Vdisk: 30, Vbulge: 0}, // normal
		},
	}

	events := model.GalaxyToEvents(g)
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}

	// All weights must be positive (no clamping artifacts)
	for i, ev := range events {
		if ev.Weight < 0 {
			t.Errorf("event %d has negative weight %f", i, ev.Weight)
		}
	}

	// Both distributions still sum to 1.0
	obsSum := events[0].Weight + events[2].Weight
	barSum := events[1].Weight + events[3].Weight
	if obsSum < 0.999 || obsSum > 1.001 {
		t.Errorf("observed sum %f != 1.0", obsSum)
	}
	if barSum < 0.999 || barSum > 1.001 {
		t.Errorf("baryonic sum %f != 1.0", barSum)
	}
}
