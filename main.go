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

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server starting on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
