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
			{Radius: 1.0, Vobs: 100, Vgas: 20, Vdisk: 90, Vbulge: 10},  // well explained
			{Radius: 5.0, Vobs: 150, Vgas: 15, Vdisk: 50, Vbulge: 5},   // poorly explained
		},
	}

	events := model.GalaxyToEvents(g)

	// 4 events per bin (gas, disk, bulge, unknown) = 8 total
	if len(events) != 8 {
		t.Fatalf("expected 8 events, got %d", len(events))
	}

	// First bin: Vobs²=10000, Vgas²=400, Vdisk²=8100, Vbulge²=100
	// fGas=0.04, fDisk=0.81, fBulge=0.01, fUnknown=0.14
	gasWeight := events[0].Weight
	if gasWeight < 0.03 || gasWeight > 0.05 {
		t.Errorf("gas fraction for bin 0: expected ~0.04, got %f", gasWeight)
	}

	// Second bin: Vobs²=22500, Vgas²=225, Vdisk²=2500, Vbulge²=25
	// fUnknown = 1 - (225+2500+25)/22500 = 1 - 0.122 = 0.878
	unknownWeight := events[7].Weight // 4th event of 2nd bin
	if unknownWeight < 0.85 || unknownWeight > 0.90 {
		t.Errorf("unknown fraction for bin 1: expected ~0.878, got %f", unknownWeight)
	}
}

func TestGalaxyToEventsWeightsSumToOne(t *testing.T) {
	g := &data.Galaxy{
		Name: "SumTest",
		Bins: []data.RadialBin{
			{Radius: 1.0, Vobs: 100, Vgas: 30, Vdisk: 80, Vbulge: 20},
			{Radius: 3.0, Vobs: 200, Vgas: 10, Vdisk: 40, Vbulge: 5},
		},
	}

	events := model.GalaxyToEvents(g)

	// Check weights sum to ~1.0 per radial bin
	for binIdx := 0; binIdx < 2; binIdx++ {
		sum := 0.0
		for j := 0; j < 4; j++ {
			sum += events[binIdx*4+j].Weight
		}
		if sum < 0.99 || sum > 1.01 {
			t.Errorf("bin %d weights sum to %f, expected ~1.0", binIdx, sum)
		}
	}
}
