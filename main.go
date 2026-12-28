package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type item struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Stock int    `json:"stock"`
}

// Fake data
var items = []item{
	{ID: 1, Name: "keyboard", Stock: 12},
	{ID: 2, Name: "monitor", Stock: 5},
}

func sendJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println(err)
	}
}

func main() {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		sendJSON(w, map[string]string{"status": "ok"})
	})
	r.Get("/items", func(w http.ResponseWriter, _ *http.Request) {
		sendJSON(w, items)
	})

	log.Println("Listening on port 8080")
	log.Fatal(http.ListenAndServe("localhost:8080", r))
}
