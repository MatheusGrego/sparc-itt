package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/MatheusGrego/sparc-itt/analysis"
)

// Server holds the analysis results and serves them over HTTP.
type Server struct {
	results *analysis.AllResults
	logger  *slog.Logger
}

// New creates a new API server.
func New(results *analysis.AllResults, logger *slog.Logger) *Server {
	return &Server{results: results, logger: logger}
}

// Start binds routes and starts listening.
func (s *Server) Start(addr string) error {
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("GET /api/galaxies", s.handleGalaxies)
	mux.HandleFunc("GET /api/galaxy/", s.handleGalaxy)
	mux.HandleFunc("GET /api/phases", s.handlePhases)

	// Static dashboard
	mux.Handle("GET /", http.FileServer(http.Dir("web")))

	s.logger.Info("dashboard at", "url", "http://"+addr)
	return http.ListenAndServe(addr, s.withCORS(mux))
}

func (s *Server) handleGalaxies(w http.ResponseWriter, r *http.Request) {
	type summary struct {
		Name        string  `json:"name"`
		BinCount    int     `json:"bin_count"`
		MeanTension float64 `json:"mean_tension"`
		MaxTension  float64 `json:"max_tension"`
		Phase       int     `json:"phase"`
		PhaseName   string  `json:"phase_name"`
		AnomalyRate float64 `json:"anomaly_rate"`
	}
	out := make([]summary, 0, len(s.results.Galaxies))
	for _, g := range s.results.Galaxies {
		out = append(out, summary{
			Name: g.Name, BinCount: g.BinCount,
			MeanTension: g.MeanTension, MaxTension: g.MaxTension,
			Phase: g.Phase, PhaseName: g.PhaseName,
			AnomalyRate: g.AnomalyRate,
		})
	}
	s.writeJSON(w, out)
}

func (s *Server) handleGalaxy(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/galaxy/")
	for _, g := range s.results.Galaxies {
		if strings.EqualFold(g.Name, name) {
			s.writeJSON(w, g)
			return
		}
	}
	http.NotFound(w, r)
}

func (s *Server) handlePhases(w http.ResponseWriter, r *http.Request) {
	type phaseEntry struct {
		Name  string `json:"name"`
		Phase int    `json:"phase"`
		Label string `json:"label"`
	}
	out := make([]phaseEntry, 0, len(s.results.Galaxies))
	for _, g := range s.results.Galaxies {
		out = append(out, phaseEntry{Name: g.Name, Phase: g.Phase, Label: g.PhaseName})
	}
	s.writeJSON(w, out)
}

func (s *Server) writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}
