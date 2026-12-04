package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testMetrics() []Metric {
	return []Metric{
		{ID: 1, Topic: "sport", Content: "Course 5km", Timestamp: time.Date(2025, 1, 5, 10, 0, 0, 0, time.UTC), CreatedAt: time.Date(2025, 1, 5, 11, 0, 0, 0, time.UTC)},
		{ID: 2, Topic: "sport", Content: "Vélo", Timestamp: time.Date(2025, 2, 10, 9, 0, 0, 0, time.UTC), CreatedAt: time.Date(2025, 2, 10, 9, 30, 0, 0, time.UTC)},
		{ID: 3, Topic: "code", Content: "Commit", Timestamp: time.Date(2025, 2, 15, 18, 0, 0, 0, time.UTC), CreatedAt: time.Date(2025, 2, 15, 18, 5, 0, 0, time.UTC)},
		{ID: 4, Topic: "code", Content: "", Timestamp: time.Date(2025, 3, 1, 8, 0, 0, 0, time.UTC), CreatedAt: time.Date(2025, 3, 1, 8, 0, 0, 0, time.UTC)},
	}
}

func get(t *testing.T, srv http.Handler, url string) (*httptest.ResponseRecorder, []map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, url, nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: statut %d, body: %s", url, rec.Code, rec.Body.String())
	}
	var out []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("GET %s: JSON invalide: %v", url, err)
	}
	return rec, out
}

func TestMetricsAll(t *testing.T) {
	srv := newServer(testMetrics())
	_, out := get(t, srv, "/metrics")
	if len(out) != 4 {
		t.Fatalf("attendu 4 métriques, reçu %d", len(out))
	}
	if out[0]["id"].(float64) != 1 || out[0]["content"] != "Course 5km" {
		t.Fatalf("premier élément inattendu: %v", out[0])
	}
}

func TestMetricsFilterTopic(t *testing.T) {
	srv := newServer(testMetrics())
	_, out := get(t, srv, "/metrics?topic=sport")
	if len(out) != 2 {
		t.Fatalf("attendu 2 métriques sport, reçu %d", len(out))
	}
	for _, m := range out {
		if m["topic"] != "sport" {
			t.Fatalf("topic inattendu: %v", m["topic"])
		}
	}
}

func TestMetricsFilterDateRange(t *testing.T) {
	srv := newServer(testMetrics())
	_, out := get(t, srv, "/metrics?from=2025-02-01&to=2025-02-28")
	if len(out) != 2 {
		t.Fatalf("attendu 2 métriques en février, reçu %d: %v", len(out), out)
	}
	for _, m := range out {
		ts := m["timestamp"].(string)
		if ts < "2025-02-01" || ts > "2025-03-01" {
			t.Fatalf("timestamp hors bornes: %s", ts)
		}
	}
}

func TestMetricsMetaOnly(t *testing.T) {
	srv := newServer(testMetrics())
	_, out := get(t, srv, "/metrics?meta=1")
	if len(out) != 4 {
		t.Fatalf("attendu 4 métriques, reçu %d", len(out))
	}
	for _, m := range out {
		if _, ok := m["content"]; ok {
			t.Fatalf("le champ content doit être absent en mode meta: %v", m)
		}
		if _, ok := m["timestamp"]; !ok {
			t.Fatalf("le champ timestamp doit être présent en mode meta: %v", m)
		}
	}
}

func TestMetricsBadDate(t *testing.T) {
	srv := newServer(testMetrics())
	req := httptest.NewRequest(http.MethodGet, "/metrics?from=not-a-date", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("attendu 400, reçu %d", rec.Code)
	}
}

func TestTopics(t *testing.T) {
	srv := newServer(testMetrics())
	req := httptest.NewRequest(http.MethodGet, "/topics", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /topics: statut %d", rec.Code)
	}
	var out []string
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("GET /topics: JSON invalide: %v", err)
	}
	if len(out) != 2 || out[0] != "code" || out[1] != "sport" {
		t.Fatalf("attendu [code sport], reçu %v", out)
	}
}

func TestLoadMetrics(t *testing.T) {
	metrics, err := loadMetrics("data/metrics.json")
	if err != nil {
		t.Fatalf("chargement de data/metrics.json: %v", err)
	}
	if len(metrics) == 0 {
		t.Fatal("aucune métrique chargée")
	}
	for _, m := range metrics {
		if m.Topic == "" || m.Timestamp.IsZero() || m.CreatedAt.IsZero() {
			t.Fatalf("métrique invalide: %+v", m)
		}
	}
}

func TestHealthz(t *testing.T) {
	srv := newServer(testMetrics())
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("healthz: statut %d body %q", rec.Code, rec.Body.String())
	}
}

func TestStaticIndex(t *testing.T) {
	h := staticHandler("web")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /: statut %d", rec.Code)
	}
	if body := rec.Body.String(); !contains(body, "calendrier") && !contains(body, "cal") {
		t.Fatalf("GET /: contenu inattendu")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
