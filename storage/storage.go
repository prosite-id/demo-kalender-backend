package storage

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/prosite-id/demo-kalender-backend/models"
)

type ReminderStore struct {
	mu       sync.RWMutex
	reminders map[string][]*models.Reminder
}

func NewReminderStore() *ReminderStore {
	return &ReminderStore{
		reminders: make(map[string][]*models.Reminder),
	}
}

func (s *ReminderStore) AddReminder(date, title, content string) (*models.Reminder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	reminder := &models.Reminder{
		ID:        uuid.New().String(),
		Date:      date,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if s.reminders[date] == nil {
		s.reminders[date] = make([]*models.Reminder, 0)
	}

	s.reminders[date] = append(s.reminders[date], reminder)
	return reminder, nil
}

func (s *ReminderStore) GetRemindersByDate(date string) []*models.Reminder {
	s.mu.RLock()
	defer s.mu.RUnlock()

	reminders := s.reminders[date]
	if reminders == nil {
		return make([]*models.Reminder, 0)
	}

	result := make([]*models.Reminder, len(reminders))
	copy(result, reminders)
	return result
}

func (s *ReminderStore) GetAllReminders() map[string][]*models.Reminder {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string][]*models.Reminder)
	for date, reminders := range s.reminders {
		result[date] = make([]*models.Reminder, len(reminders))
		copy(result[date], reminders)
	}
	return result
}
