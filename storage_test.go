package main

import (
	"os"
	"testing"
	"time"
)

func setupTestDB(t *testing.T) *SQLiteStore {
	testDB := "test.db"
	os.Remove(testDB)

	store, err := NewSQLiteStore(testDB)
	if err != nil {
		t.Fatalf("Failed to create test database: %v", err)
	}

	t.Cleanup(func() {
		store.Close()
		os.Remove(testDB)
	})

	return store
}

func TestCreateReminder(t *testing.T) {
	store := setupTestDB(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Rapat tim pemasaran",
		Notes: "Bahas rencana promo paket wisata Bali",
		Color: "blue",
	}

	err := store.Create(reminder)
	if err != nil {
		t.Errorf("Failed to create reminder: %v", err)
	}

	if reminder.ID == 0 {
		t.Error("Reminder ID should be set after creation")
	}

	if reminder.CreateAt.IsZero() {
		t.Error("CreateAt should be set after creation")
	}
}

func TestGetByID(t *testing.T) {
	store := setupTestDB(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Rapat tim pemasaran",
		Notes: "Bahas rencana promo paket wisata Bali",
		Color: "blue",
	}

	err := store.Create(reminder)
	if err != nil {
		t.Fatalf("Failed to create reminder: %v", err)
	}

	retrieved, err := store.GetByID(reminder.ID)
	if err != nil {
		t.Errorf("Failed to get reminder: %v", err)
	}

	if retrieved.Title != reminder.Title {
		t.Errorf("Expected title %s, got %s", reminder.Title, retrieved.Title)
	}

	if retrieved.Time != reminder.Time {
		t.Errorf("Expected time %s, got %s", reminder.Time, retrieved.Time)
	}
}

func TestGetByDate(t *testing.T) {
	store := setupTestDB(t)

	date := time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC)

	reminders := []*Reminder{
		{
			Date:  date,
			Time:  "08:00",
			Title: "Rapat pagi",
			Color: "blue",
		},
		{
			Date:  date,
			Time:  "13:30",
			Title: "Kirim penawaran",
			Color: "green",
		},
		{
			Date:  date,
			Time:  "19:00",
			Title: "Ulang tahun Rina",
			Color: "red",
		},
	}

	for _, r := range reminders {
		err := store.Create(r)
		if err != nil {
			t.Fatalf("Failed to create reminder: %v", err)
		}
	}

	retrieved, err := store.GetByDate(date)
	if err != nil {
		t.Errorf("Failed to get reminders by date: %v", err)
	}

	if len(retrieved) != 3 {
		t.Errorf("Expected 3 reminders, got %d", len(retrieved))
	}

	if retrieved[0].Time != "08:00" {
		t.Errorf("Expected first reminder at 08:00, got %s", retrieved[0].Time)
	}

	if retrieved[1].Time != "13:30" {
		t.Errorf("Expected second reminder at 13:30, got %s", retrieved[1].Time)
	}
}

func TestGetByMonth(t *testing.T) {
	store := setupTestDB(t)

	reminders := []*Reminder{
		{
			Date:  time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Meeting 1",
			Color: "blue",
		},
		{
			Date:  time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC),
			Time:  "14:00",
			Title: "Meeting 2",
			Color: "green",
		},
		{
			Date:  time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC),
			Time:  "16:00",
			Title: "Meeting 3",
			Color: "red",
		},
		{
			Date:  time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC),
			Time:  "09:00",
			Title: "April Meeting",
			Color: "yellow",
		},
	}

	for _, r := range reminders {
		err := store.Create(r)
		if err != nil {
			t.Fatalf("Failed to create reminder: %v", err)
		}
	}

	marchReminders, err := store.GetByMonth(2027, time.March)
	if err != nil {
		t.Errorf("Failed to get reminders by month: %v", err)
	}

	if len(marchReminders) != 3 {
		t.Errorf("Expected 3 reminders in March, got %d", len(marchReminders))
	}

	aprilReminders, err := store.GetByMonth(2027, time.April)
	if err != nil {
		t.Errorf("Failed to get April reminders: %v", err)
	}

	if len(aprilReminders) != 1 {
		t.Errorf("Expected 1 reminder in April, got %d", len(aprilReminders))
	}
}

func TestUpdateReminder(t *testing.T) {
	store := setupTestDB(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Original Title",
		Color: "blue",
	}

	err := store.Create(reminder)
	if err != nil {
		t.Fatalf("Failed to create reminder: %v", err)
	}

	reminder.Title = "Updated Title"
	reminder.Color = "red"

	err = store.Update(reminder)
	if err != nil {
		t.Errorf("Failed to update reminder: %v", err)
	}

	retrieved, err := store.GetByID(reminder.ID)
	if err != nil {
		t.Fatalf("Failed to get reminder: %v", err)
	}

	if retrieved.Title != "Updated Title" {
		t.Errorf("Expected updated title 'Updated Title', got %s", retrieved.Title)
	}

	if retrieved.Color != "red" {
		t.Errorf("Expected updated color 'red', got %s", retrieved.Color)
	}
}

func TestDeleteReminder(t *testing.T) {
	store := setupTestDB(t)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "To be deleted",
		Color: "blue",
	}

	err := store.Create(reminder)
	if err != nil {
		t.Fatalf("Failed to create reminder: %v", err)
	}

	err = store.Delete(reminder.ID)
	if err != nil {
		t.Errorf("Failed to delete reminder: %v", err)
	}

	_, err = store.GetByID(reminder.ID)
	if err == nil {
		t.Error("Expected error when retrieving deleted reminder")
	}
}

func TestCountReminders(t *testing.T) {
	store := setupTestDB(t)

	count, err := store.Count()
	if err != nil {
		t.Errorf("Failed to count reminders: %v", err)
	}

	if count != 0 {
		t.Errorf("Expected 0 reminders initially, got %d", count)
	}

	for i := 0; i < 5; i++ {
		reminder := &Reminder{
			Date:  time.Date(2027, 3, int(i%28)+1, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Test reminder",
			Color: "blue",
		}
		err := store.Create(reminder)
		if err != nil {
			t.Fatalf("Failed to create reminder: %v", err)
		}
	}

	count, err = store.Count()
	if err != nil {
		t.Errorf("Failed to count reminders: %v", err)
	}

	if count != 5 {
		t.Errorf("Expected 5 reminders, got %d", count)
	}
}

func TestGetAll(t *testing.T) {
	store := setupTestDB(t)

	for i := 1; i <= 5; i++ {
		reminder := &Reminder{
			Date:  time.Date(2027, 3, i, 0, 0, 0, 0, time.UTC),
			Time:  "10:00",
			Title: "Test reminder",
			Color: "blue",
		}
		err := store.Create(reminder)
		if err != nil {
			t.Fatalf("Failed to create reminder: %v", err)
		}
	}

	reminders, err := store.GetAll()
	if err != nil {
		t.Errorf("Failed to get all reminders: %v", err)
	}

	if len(reminders) != 5 {
		t.Errorf("Expected 5 reminders, got %d", len(reminders))
	}
}

func TestReminderService(t *testing.T) {
	store := setupTestDB(t)

	service := NewReminderService(store)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Team meeting",
		Notes: "Discuss Q1 plans",
		Color: "blue",
	}

	err := service.AddReminder(reminder)
	if err != nil {
		t.Errorf("Failed to add reminder: %v", err)
	}

	stats, err := service.GetMonthlyStats(2027, time.March)
	if err != nil {
		t.Errorf("Failed to get monthly stats: %v", err)
	}

	if stats.TotalReminders != 1 {
		t.Errorf("Expected 1 reminder, got %d", stats.TotalReminders)
	}

	if stats.NextReminderDate != reminder.Date {
		t.Errorf("Expected next reminder date %v, got %v", reminder.Date, stats.NextReminderDate)
	}
}
