package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/prosite-id/demo-kalender-backend/handlers"
	"github.com/prosite-id/demo-kalender-backend/storage"
)

func main() {
	store := storage.NewReminderStore()
	reminderHandler := handlers.NewRemindersHandler(store)

	http.HandleFunc("/reminders", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			reminderHandler.HandleAddReminder(w, r)
		} else if r.Method == http.MethodGet {
			reminderHandler.HandleGetReminders(w, r)
		} else {
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/healthz", healthzHandler)
	http.Handle("/", http.FileServer(http.Dir("./prototipe")))

	// Initialize database (from T-169)
	dbStore, err := NewSQLiteStore("reminders.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbStore.Close()

	service := NewReminderService(dbStore)
	http.HandleFunc("/api/reminders", remindersHandler(service))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server started on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"ok"}`)
}

func remindersHandler(service *ReminderService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"message":"reminders endpoint"}`)
	}
}
