package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Vehicle struct {
	ID		string 	`json:"id"`
	Model	string	`json:"model"`
	Year	string	`json:"year"`
}

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Context-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status.ok"}`))
	})

	mux.HandleFunc("/api/v1/vehicles", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return 
		}
		w.Header().Set("Context-Type", "application/json")
		w.Header().Set("X-Context-Type-Options", "nosniff")

		vehicle :=  []Vehicle{
			{ID: "VIN-001", Model: "Hilux GR-Sport", Year: "2026"},
			{ID: "VIN-002", Model: "Corolla Cross Hybrid", Year: "2026"},
		}
		_= json.NewEncoder(w).Encode(vehicle)
	})
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Product Security API listening on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}