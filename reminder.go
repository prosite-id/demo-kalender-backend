package main

import (
	"time"
)

type Reminder struct {
	ID       int       `json:"id"`
	Date     time.Time `json:"date"`
	Time     string    `json:"time"`
	Title    string    `json:"title"`
	Notes    string    `json:"notes"`
	Color    string    `json:"color"`
	CreateAt time.Time `json:"created_at"`
	UpdateAt time.Time `json:"updated_at"`
}

type ReminderStore interface {
	Create(reminder *Reminder) error
	GetByID(id int) (*Reminder, error)
	GetByDate(date time.Time) ([]*Reminder, error)
	GetByMonth(year int, month time.Month) ([]*Reminder, error)
	Update(reminder *Reminder) error
	Delete(id int) error
	GetAll() ([]*Reminder, error)
	Count() (int, error)
}
