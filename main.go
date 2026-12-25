package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	store, err := NewSQLiteStore(databasePath())
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer store.Close()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server started on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, routes(NewReminderService(store))); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ok"}`)
}
