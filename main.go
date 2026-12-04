package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", ":8080", "adresse d'écoute (ex: :8080)")
	data := flag.String("data", "data/metrics.json", "chemin du fichier JSON source")
	web := flag.String("web", "web", "répertoire de l'interface web statique")
	flag.Parse()

	metrics, err := loadMetrics(*data)
	if err != nil {
		log.Fatalf("chargement des métriques: %v", err)
	}
	log.Printf("%d événements chargés depuis %s (%d topics)", len(metrics), *data, len(topics(metrics)))

	srv := newServer(metrics)
	mux := http.NewServeMux()
	mux.Handle("/metrics", srv)
	mux.Handle("/topics", srv)
	mux.Handle("/healthz", srv)
	mux.Handle("/data/", http.StripPrefix("/data/", http.FileServer(http.Dir("data"))))
	mux.Handle("/", staticHandler(*web))

	log.Printf("serveur démarré sur http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
