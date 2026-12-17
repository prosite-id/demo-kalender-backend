package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestPackageInitialization(t *testing.T) {
	t.Run("can create database", func(t *testing.T) {
		testDB := "test_init.db"
		defer os.Remove(testDB)

		store, err := NewSQLiteStore(testDB)
		if err != nil {
			t.Fatalf("Failed to create store: %v", err)
		}
		defer store.Close()

		if store == nil {
			t.Error("Store should not be nil")
		}
	})

	t.Run("can create reminder", func(t *testing.T) {
		testDB := "test_create.db"
		defer os.Remove(testDB)

		store, err := NewSQLiteStore(testDB)
		if err != nil {
			t.Fatalf("Failed to create store: %v", err)
		}
		defer store.Close()

		reminder := &Reminder{
			Date:  time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Test",
			Color: "blue",
		}

		err = store.Create(reminder)
		if err != nil {
			t.Errorf("Failed to create reminder: %v", err)
		}

		if reminder.ID == 0 {
			t.Error("Reminder ID should be set")
		}
	})

	t.Run("service works", func(t *testing.T) {
		testDB := "test_service_init.db"
		defer os.Remove(testDB)

		store, err := NewSQLiteStore(testDB)
		if err != nil {
			t.Fatalf("Failed to create store: %v", err)
		}
		defer store.Close()

		service := NewReminderService(store)
		if service == nil {
			t.Error("Service should not be nil")
		}
	})
}

func TestHealthzHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	healthzHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	body, _ := io.ReadAll(w.Body)
	if string(body) != `{"status":"ok"}` {
		t.Errorf("expected body {\"status\":\"ok\"}, got %s", string(body))
	}

	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", ct)
	}
}
