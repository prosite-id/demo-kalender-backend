package main

import (
	"os"
	"testing"
	"time"
)

func setupTestService(t *testing.T) *ReminderService {
	testDB := "test_service.db"
	os.Remove(testDB)

	store, err := NewSQLiteStore(testDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	t.Cleanup(func() {
		store.Close()
		os.Remove(testDB)
	})

	return NewReminderService(store)
}

func TestAddReminder(t *testing.T) {
	service := setupTestService(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Team meeting",
		Notes: "Q1 planning",
	}

	err := service.AddReminder(reminder)
	if err != nil {
		t.Errorf("Failed to add reminder: %v", err)
	}

	if reminder.ID == 0 {
		t.Error("Reminder ID should be set")
	}

	if reminder.Color != "blue" {
		t.Errorf("Expected default color 'blue', got %s", reminder.Color)
	}
}

func TestAddReminderValidation(t *testing.T) {
	service := setupTestService(t)

	tests := []struct {
		name    string
		reminder *Reminder
		wantErr bool
	}{
		{
			name:    "valid reminder",
			reminder: &Reminder{
				Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
				Time:  "08:00",
				Title: "Meeting",
			},
			wantErr: false,
		},
		{
			name:    "missing title",
			reminder: &Reminder{
				Date: time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
				Time: "08:00",
			},
			wantErr: true,
		},
		{
			name:    "missing date",
			reminder: &Reminder{
				Time:  "08:00",
				Title: "Meeting",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.AddReminder(tt.reminder)
			if (err != nil) != tt.wantErr {
				t.Errorf("AddReminder() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetRemindersByDate(t *testing.T) {
	service := setupTestService(t)

	date := time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC)

	reminders := []*Reminder{
		{
			Date:  date,
			Time:  "19:00",
			Title: "Evening event",
		},
		{
			Date:  date,
			Time:  "08:00",
			Title: "Morning meeting",
		},
		{
			Date:  date,
			Time:  "13:30",
			Title: "Afternoon task",
		},
	}

	for _, r := range reminders {
		err := service.AddReminder(r)
		if err != nil {
			t.Fatalf("Failed to add reminder: %v", err)
		}
	}

	retrieved, err := service.GetRemindersByDate(date)
	if err != nil {
		t.Errorf("Failed to get reminders: %v", err)
	}

	if len(retrieved) != 3 {
		t.Errorf("Expected 3 reminders, got %d", len(retrieved))
	}

	if retrieved[0].Time != "08:00" {
		t.Errorf("Expected first reminder at 08:00, got %s", retrieved[0].Time)
	}

	if retrieved[2].Time != "19:00" {
		t.Errorf("Expected last reminder at 19:00, got %s", retrieved[2].Time)
	}
}

func TestGetMonthlyStats(t *testing.T) {
	service := setupTestService(t)

	reminders := []*Reminder{
		{
			Date:  time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Task 1",
		},
		{
			Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
			Time:  "14:00",
			Title: "Task 2",
		},
		{
			Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
			Time:  "15:00",
			Title: "Task 3",
		},
		{
			Date:  time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC),
			Time:  "09:00",
			Title: "Task 4",
		},
	}

	for _, r := range reminders {
		err := service.AddReminder(r)
		if err != nil {
			t.Fatalf("Failed to add reminder: %v", err)
		}
	}

	stats, err := service.GetMonthlyStats(2027, time.March)
	if err != nil {
		t.Errorf("Failed to get stats: %v", err)
	}

	if stats.TotalReminders != 4 {
		t.Errorf("Expected 4 reminders, got %d", stats.TotalReminders)
	}

	if stats.DaysWithReminders != 3 {
		t.Errorf("Expected 3 days with reminders, got %d", stats.DaysWithReminders)
	}

	if stats.RemindersPerDay[3] != 2 {
		t.Errorf("Expected 2 reminders on day 3, got %d", stats.RemindersPerDay[3])
	}

	if stats.RemindersPerDay[1] != 1 {
		t.Errorf("Expected 1 reminder on day 1, got %d", stats.RemindersPerDay[1])
	}
}

func TestServiceUpdateReminder(t *testing.T) {
	service := setupTestService(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Original",
		Color: "blue",
	}

	err := service.AddReminder(reminder)
	if err != nil {
		t.Fatalf("Failed to add reminder: %v", err)
	}

	reminder.Title = "Updated"
	reminder.Color = "red"

	err = service.UpdateReminder(reminder)
	if err != nil {
		t.Errorf("Failed to update reminder: %v", err)
	}
}

func TestRemoveReminder(t *testing.T) {
	service := setupTestService(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "To delete",
	}

	err := service.AddReminder(reminder)
	if err != nil {
		t.Fatalf("Failed to add reminder: %v", err)
	}

	err = service.RemoveReminder(reminder.ID)
	if err != nil {
		t.Errorf("Failed to remove reminder: %v", err)
	}

	reminders, err := service.GetRemindersByDate(reminder.Date)
	if err != nil {
		t.Fatalf("Failed to get reminders: %v", err)
	}

	if len(reminders) != 0 {
		t.Errorf("Expected 0 reminders after deletion, got %d", len(reminders))
	}
}

func TestGetYearlyStats(t *testing.T) {
	service := setupTestService(t)

	for month := 1; month <= 3; month++ {
		reminder := &Reminder{
			Date:  time.Date(2027, time.Month(month), 1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Monthly reminder",
		}
		err := service.AddReminder(reminder)
		if err != nil {
			t.Fatalf("Failed to add reminder: %v", err)
		}
	}

	stats, err := service.GetYearlyStats(2027)
	if err != nil {
		t.Errorf("Failed to get yearly stats: %v", err)
	}

	if len(stats) != 12 {
		t.Errorf("Expected stats for 12 months, got %d", len(stats))
	}

	if stats[time.January].TotalReminders != 1 {
		t.Errorf("Expected 1 reminder in January, got %d", stats[time.January].TotalReminders)
	}

	if stats[time.April].TotalReminders != 0 {
		t.Errorf("Expected 0 reminders in April, got %d", stats[time.April].TotalReminders)
	}
}

func TestSearchReminders(t *testing.T) {
	service := setupTestService(t)

	reminders := []*Reminder{
		{
			Date:  time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Team meeting",
		},
		{
			Date:  time.Date(2027, 3, 2, 0, 0, 0, 0, time.UTC),
			Time:  "14:00",
			Title: "Project meeting",
		},
		{
			Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
			Time:  "09:00",
			Title: "Lunch break",
		},
	}

	for _, r := range reminders {
		err := service.AddReminder(r)
		if err != nil {
			t.Fatalf("Failed to add reminder: %v", err)
		}
	}

	results, err := service.SearchReminders("meeting")
	if err != nil {
		t.Errorf("Failed to search reminders: %v", err)
	}

	if len(results) != 2 {
		t.Errorf("Expected 2 results for 'meeting', got %d", len(results))
	}
}
