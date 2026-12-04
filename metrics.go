package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

// Metric est un événement rattaché à un topic.
type Metric struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

// metricMeta est la représentation "metadata seule" (sans le contenu).
type metricMeta struct {
	ID        int64     `json:"id"`
	Topic     string    `json:"topic"`
	Timestamp time.Time `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
}

// loadMetrics lit et valide le fichier JSON source.
func loadMetrics(path string) ([]Metric, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("lecture de %s: %w", path, err)
	}
	var metrics []Metric
	if err := json.Unmarshal(raw, &metrics); err != nil {
		return nil, fmt.Errorf("décodage de %s: %w", path, err)
	}
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].Timestamp.Equal(metrics[j].Timestamp) {
			return metrics[i].ID < metrics[j].ID
		}
		return metrics[i].Timestamp.Before(metrics[j].Timestamp)
	})
	return metrics, nil
}

// parseDate accepte une date YYYY-MM-DD ou un timestamp RFC3339.
func parseDate(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("date invalide %q (attendu: YYYY-MM-DD ou RFC3339)", s)
}

// filterMetrics renvoie les événements d'un topic entre from et to (bornes incluses).
// Si topic est vide, tous les topics sont inclus. Des bornes vides signifient "sans limite".
func filterMetrics(metrics []Metric, topic string, from, to time.Time) []Metric {
	var out []Metric
	for _, m := range metrics {
		if topic != "" && m.Topic != topic {
			continue
		}
		if !from.IsZero() && m.Timestamp.Before(from) {
			continue
		}
		if !to.IsZero() && m.Timestamp.After(to) {
			continue
		}
		out = append(out, m)
	}
	return out
}

// topics liste les topics distincts, triés par nom.
func topics(metrics []Metric) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range metrics {
		if !seen[m.Topic] {
			seen[m.Topic] = true
			out = append(out, m.Topic)
		}
	}
	sort.Strings(out)
	return out
}
