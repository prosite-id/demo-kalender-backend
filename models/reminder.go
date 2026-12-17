package models

import "time"

type Reminder struct {
	ID        string    `json:"id"`
	Date      string    `json:"date"` // Format: YYYY-MM-DD
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
