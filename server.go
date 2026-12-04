package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// server encapsule les dépendances des handlers HTTP.
type server struct {
	metrics []Metric
	mux     *http.ServeMux
}

func newServer(metrics []Metric) *server {
	s := &server{metrics: metrics, mux: http.NewServeMux()}
	s.mux.HandleFunc("GET /metrics", s.handleMetrics)
	s.mux.HandleFunc("GET /topics", s.handleTopics)
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleMetrics répond à GET /metrics avec la liste des événements.
// Paramètres de requête :
//   - topic : filtre sur un topic
//   - from / to : bornes de dates (YYYY-MM-DD ou RFC3339), inclusives
//   - meta=1 : ne renvoie que les métadonnées (sans le contenu)
func (s *server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var from, to time.Time
	var err error
	if v := q.Get("from"); v != "" {
		if from, err = parseDate(v); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	if v := q.Get("to"); v != "" {
		if to, err = parseDate(v); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	// "to" en date seule couvre toute la journée.
	if v := q.Get("to"); len(v) == 10 {
		to = to.Add(24*time.Hour - time.Nanosecond)
	}

	filtered := filterMetrics(s.metrics, q.Get("topic"), from, to)

	metaOnly := q.Get("meta") == "1" || q.Get("meta") == "true"
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if metaOnly {
		out := make([]metricMeta, 0, len(filtered))
		for _, m := range filtered {
			out = append(out, metricMeta{ID: m.ID, Topic: m.Topic, Timestamp: m.Timestamp, CreatedAt: m.CreatedAt})
		}
		writeJSON(w, out)
		return
	}
	writeJSON(w, filtered)
}

// handleTopics répond à GET /topics avec la liste des topics disponibles.
func (s *server) handleTopics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	writeJSON(w, topics(s.metrics))
}

func writeJSON(w http.ResponseWriter, v any) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("erreur d'encodage JSON: %v", err)
	}
}

// staticHandler sert l'interface web statique (la racine sert index.html).
func staticHandler(dir string) http.Handler {
	return http.FileServer(http.Dir(dir))
}
