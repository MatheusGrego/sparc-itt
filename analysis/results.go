package analysis

// BinTension holds tension data for one radial bin.
type BinTension struct {
	Radius      float64 `json:"radius"`
	Tension     float64 `json:"tension"`
	Concealment float64 `json:"concealment"`
	FGas        float64 `json:"f_gas"`
	FDisk       float64 `json:"f_disk"`
	FBulge      float64 `json:"f_bulge"`
	FUnknown    float64 `json:"f_unknown"`
}

// GalaxyResult holds the full analysis for one galaxy.
type GalaxyResult struct {
	Name        string       `json:"name"`
	BinCount    int          `json:"bin_count"`
	Bins        []BinTension `json:"bins"`
	MeanTension float64      `json:"mean_tension"`
	MaxTension  float64      `json:"max_tension"`
	Phase       int          `json:"phase"`       // 0-3 from ITT temporal
	PhaseName   string       `json:"phase_name"`
	AnomalyRate float64      `json:"anomaly_rate"`
	GraphJSON   string       `json:"graph_json"`  // engine JSON export
	GraphDOT    string       `json:"graph_dot"`   // engine DOT export
}

// AllResults holds the full SPARC analysis.
type AllResults struct {
	Galaxies []GalaxyResult `json:"galaxies"`
	Count    int            `json:"count"`
}
