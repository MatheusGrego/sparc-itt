package analysis_test

import (
	"context"
	"log/slog"
	"math"
	"os"
	"testing"

	"github.com/MatheusGrego/sparc-itt/analysis"
	"github.com/MatheusGrego/sparc-itt/data"
)

func TestBinTensionVelocityFields(t *testing.T) {
	g := &data.Galaxy{
		Name: "VelTest",
		Bins: []data.RadialBin{
			{Radius: 1.0, Vobs: 80.0, Vgas: 20.0, Vdisk: 60.0, Vbulge: 0.0},
			{Radius: 3.0, Vobs: 120.0, Vgas: 15.0, Vdisk: 40.0, Vbulge: 10.0},
			{Radius: 6.0, Vobs: 130.0, Vgas: 10.0, Vdisk: 30.0, Vbulge: 5.0},
		},
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	gr, err := analysis.AnalyzeGalaxy(context.Background(), g, logger)
	if err != nil {
		t.Fatalf("AnalyzeGalaxy: %v", err)
	}
	if len(gr.Bins) == 0 {
		t.Fatal("expected bins in result")
	}
	for i, bt := range gr.Bins {
		if bt.VObs <= 0 {
			t.Errorf("bin %d: VObs=%f, want >0", i, bt.VObs)
		}
		if bt.VBar <= 0 {
			t.Errorf("bin %d: VBar=%f, want >0", i, bt.VBar)
		}
	}
	if gr.Bins[0].VObs != 80.0 {
		t.Errorf("bin 0: VObs=%f, want 80.0", gr.Bins[0].VObs)
	}
	wantVBar0 := math.Sqrt(20*20 + 60*60)
	if math.Abs(gr.Bins[0].VBar-wantVBar0) > 0.001 {
		t.Errorf("bin 0: VBar=%f, want %f", gr.Bins[0].VBar, wantVBar0)
	}
}
