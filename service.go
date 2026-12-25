package main

import (
	"fmt"
	"sort"
	"time"
)

type MonthlyStats struct {
	Year             int
	Month            time.Month
	TotalReminders   int
	DaysWithReminders int
	NextReminderDate time.Time
	RemindersPerDay  map[int]int
}

type ReminderService struct {
	store ReminderStore
}

func NewReminderService(store ReminderStore) *ReminderService {
	return &ReminderService{
		store: store,
	}
}

func (s *ReminderService) AddReminder(reminder *Reminder) error {
	if reminder.Title == "" {
		return fmt.Errorf("reminder title cannot be empty")
	}

	if reminder.Date.IsZero() {
		return fmt.Errorf("reminder date cannot be empty")
	}

	if reminder.Color == "" {
		reminder.Color = "blue"
	}

	return s.store.Create(reminder)
}

func (s *ReminderService) UpdateReminder(reminder *Reminder) error {
	if reminder.ID == 0 {
		return fmt.Errorf("reminder ID must be set")
	}

	if reminder.Title == "" {
		return fmt.Errorf("reminder title cannot be empty")
	}

	return s.store.Update(reminder)
}

func (s *ReminderService) RemoveReminder(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid reminder ID")
	}

	return s.store.Delete(id)
}

// ListReminders returns every reminder, in order of date and time.
func (s *ReminderService) ListReminders() ([]*Reminder, error) {
	return s.store.GetAll()
}

func (s *ReminderService) GetRemindersByDate(date time.Time) ([]*Reminder, error) {
	reminders, err := s.store.GetByDate(date)
	if err != nil {
		return nil, err
	}

	sort.Slice(reminders, func(i, j int) bool {
		return reminders[i].Time < reminders[j].Time
	})

	return reminders, nil
}

func (s *ReminderService) GetMonthlyStats(year int, month time.Month) (*MonthlyStats, error) {
	reminders, err := s.store.GetByMonth(year, month)
	if err != nil {
		return nil, err
	}

	stats := &MonthlyStats{
		Year:            year,
		Month:           month,
		TotalReminders:  len(reminders),
		RemindersPerDay: make(map[int]int),
	}

	daysWithReminders := make(map[int]bool)
	var nextReminder *Reminder

	now := time.Now()
	for _, reminder := range reminders {
		day := reminder.Date.Day()
		daysWithReminders[day] = true
		stats.RemindersPerDay[day]++

		if reminder.Date.After(now) && nextReminder == nil {
			nextReminder = reminder
		}
	}

	stats.DaysWithReminders = len(daysWithReminders)

	if nextReminder != nil {
		stats.NextReminderDate = nextReminder.Date
	}

	return stats, nil
}

func (s *ReminderService) GetYearlyStats(year int) (map[time.Month]*MonthlyStats, error) {
	monthlyStats := make(map[time.Month]*MonthlyStats)

	for month := time.January; month <= time.December; month++ {
		stats, err := s.GetMonthlyStats(year, month)
		if err != nil {
			return nil, err
		}

		monthlyStats[month] = stats
	}

	return monthlyStats, nil
}

func (s *ReminderService) SearchReminders(title string) ([]*Reminder, error) {
	all, err := s.store.GetAll()
	if err != nil {
		return nil, err
	}

	var results []*Reminder
	for _, reminder := range all {
		if matchString(reminder.Title, title) {
			results = append(results, reminder)
		}
	}

	return results, nil
}

func matchString(text, pattern string) bool {
	for _, char := range pattern {
		found := false
		for i, c := range text {
			if c == char {
				text = text[i+1:]
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
