package main

import (
	"fmt"
	"log"
	"time"
)

func main() {
	fmt.Println("Demo Kalender Backend - Reminder Storage Service")

	store, err := NewSQLiteStore("reminders.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer store.Close()

	service := NewReminderService(store)

	reminder := &Reminder{
		Date:  time.Date(2027, 3, 3, 0, 0, 0, 0, time.UTC),
		Time:  "08:00",
		Title: "Rapat tim pemasaran",
		Notes: "Bahas rencana promo paket wisata Bali bulan April di ruang rapat lantai 2.",
		Color: "blue",
	}

	err = service.AddReminder(reminder)
	if err != nil {
		log.Fatalf("Failed to add reminder: %v", err)
	}

	fmt.Printf("Reminder added with ID: %d\n", reminder.ID)

	stats, err := service.GetMonthlyStats(2027, time.March)
	if err != nil {
		log.Fatalf("Failed to get stats: %v", err)
	}

	fmt.Printf("March 2027 Statistics:\n")
	fmt.Printf("  Total Reminders: %d\n", stats.TotalReminders)
	fmt.Printf("  Days with Reminders: %d\n", stats.DaysWithReminders)
}
