package analysis

// BinTension holds tension data for one radial bin.
type BinTension struct {
	Radius      float64 `json:"radius"`
	Tension     float64 `json:"tension"`
	Concealment float64 `json:"concealment"`
	WObs        float64 `json:"w_obs"`      // Vobs² / ΣVobs² — observed weight
	WBar        float64 `json:"w_bar"`      // Vbar² / ΣVbar² — baryonic weight
	Deficit     float64 `json:"deficit"`    // max(0, 1 - Vbar²/Vobs²) — local DM fraction
	GBarA0      float64 `json:"g_bar_a0"`   // baryonic centripetal accel in units of a₀
	VObs        float64 `json:"vobs_kms"`   // observed rotation velocity (km/s)
	VBar        float64 `json:"vbar_kms"`   // baryonic rotation velocity = sqrt(Vgas²+Vdisk²+Vbulge²) km/s
}

// GalaxyResult holds the full analysis for one galaxy.
type GalaxyResult struct {
	Name              string       `json:"name"`
	BinCount          int          `json:"bin_count"`
	Bins              []BinTension `json:"bins"`
	MeanTension       float64      `json:"mean_tension"`
	MaxTension        float64      `json:"max_tension"`
	Phase             int          `json:"phase"`              // 0-3 from ITT temporal
	PhaseName         string       `json:"phase_name"`
	AnomalyRate       float64      `json:"anomaly_rate"`
	GlobalJSD         float64      `json:"global_jsd"`         // JSD(Vobs²_norm, Vbar²_norm)
	PeakTensionRadius float64      `json:"peak_tension_radius"` // radius of max-tension bin
	MONDRadius        float64      `json:"mond_radius"`         // radius where g_bar ≈ a₀; -1 if galaxy is deep-MOND
	TauInnerFrac      float64      `json:"tau_inner_frac"`      // mean τ inner-half / mean τ outer-half
	TauPeakPosNorm    float64      `json:"tau_peak_pos_norm"`   // r_peak_τ / r_max ∈ [0,1]
	TauMonotonicity   float64      `json:"tau_monotonicity"`    // Spearman ρ(r, τ) ∈ [−1,1]
	ProfileClass      string       `json:"profile_class"`       // cusp | core | outer | flat
	GraphJSON         string       `json:"graph_json"`
	GraphDOT          string       `json:"graph_dot"`
}

// AllResults holds the full SPARC analysis.
type AllResults struct {
	Galaxies []GalaxyResult `json:"galaxies"`
	Count    int            `json:"count"`
}
