package main

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteStore struct {
	db *sql.DB
	mu sync.RWMutex
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	store := &SQLiteStore{db: db}
	if err := store.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteStore) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS reminders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date DATE NOT NULL,
		time TEXT NOT NULL,
		title TEXT NOT NULL,
		notes TEXT,
		color TEXT DEFAULT 'blue',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_reminders_date ON reminders(date);
	CREATE INDEX IF NOT EXISTS idx_reminders_date_time ON reminders(date, time);
	`

	_, err := s.db.Exec(schema)
	return err
}

func (s *SQLiteStore) Create(reminder *Reminder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	reminder.CreateAt = now
	reminder.UpdateAt = now

	result, err := s.db.Exec(
		`INSERT INTO reminders (date, time, title, notes, color, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		reminder.Date.Format("2006-01-02"),
		reminder.Time,
		reminder.Title,
		reminder.Notes,
		reminder.Color,
		reminder.CreateAt,
		reminder.UpdateAt,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	reminder.ID = int(id)
	return nil
}

func (s *SQLiteStore) GetByID(id int) (*Reminder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	reminder := &Reminder{}
	var dateStr string

	err := s.db.QueryRow(
		`SELECT id, strftime('%Y-%m-%d', date), time, title, notes, color, created_at, updated_at
		 FROM reminders WHERE id = ?`,
		id,
	).Scan(
		&reminder.ID,
		&dateStr,
		&reminder.Time,
		&reminder.Title,
		&reminder.Notes,
		&reminder.Color,
		&reminder.CreateAt,
		&reminder.UpdateAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("reminder not found")
		}
		return nil, err
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}
	reminder.Date = date

	return reminder, nil
}

func (s *SQLiteStore) GetByDate(date time.Time) ([]*Reminder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dateStr := date.Format("2006-01-02")
	rows, err := s.db.Query(
		`SELECT id, strftime('%Y-%m-%d', date), time, title, notes, color, created_at, updated_at
		 FROM reminders WHERE date = ? ORDER BY time ASC`,
		dateStr,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []*Reminder
	for rows.Next() {
		reminder := &Reminder{}
		var dateStr string

		err := rows.Scan(
			&reminder.ID,
			&dateStr,
			&reminder.Time,
			&reminder.Title,
			&reminder.Notes,
			&reminder.Color,
			&reminder.CreateAt,
			&reminder.UpdateAt,
		)
		if err != nil {
			return nil, err
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		reminder.Date = date

		reminders = append(reminders, reminder)
	}

	return reminders, rows.Err()
}

func (s *SQLiteStore) GetByMonth(year int, month time.Month) ([]*Reminder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	startDate := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	endDate := startDate.AddDate(0, 1, -1)

	rows, err := s.db.Query(
		`SELECT id, strftime('%Y-%m-%d', date), time, title, notes, color, created_at, updated_at
		 FROM reminders WHERE date >= ? AND date <= ? ORDER BY date ASC, time ASC`,
		startDate.Format("2006-01-02"),
		endDate.Format("2006-01-02"),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []*Reminder
	for rows.Next() {
		reminder := &Reminder{}
		var dateStr string

		err := rows.Scan(
			&reminder.ID,
			&dateStr,
			&reminder.Time,
			&reminder.Title,
			&reminder.Notes,
			&reminder.Color,
			&reminder.CreateAt,
			&reminder.UpdateAt,
		)
		if err != nil {
			return nil, err
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		reminder.Date = date

		reminders = append(reminders, reminder)
	}

	return reminders, rows.Err()
}

func (s *SQLiteStore) Update(reminder *Reminder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	reminder.UpdateAt = time.Now()

	result, err := s.db.Exec(
		`UPDATE reminders SET date = ?, time = ?, title = ?, notes = ?, color = ?, updated_at = ?
		 WHERE id = ?`,
		reminder.Date.Format("2006-01-02"),
		reminder.Time,
		reminder.Title,
		reminder.Notes,
		reminder.Color,
		reminder.UpdateAt,
		reminder.ID,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("reminder not found")
	}

	return nil
}

func (s *SQLiteStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	result, err := s.db.Exec("DELETE FROM reminders WHERE id = ?", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("reminder not found")
	}

	return nil
}

func (s *SQLiteStore) GetAll() ([]*Reminder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rows, err := s.db.Query(
		`SELECT id, strftime('%Y-%m-%d', date), time, title, notes, color, created_at, updated_at
		 FROM reminders ORDER BY date ASC, time ASC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []*Reminder
	for rows.Next() {
		reminder := &Reminder{}
		var dateStr string

		err := rows.Scan(
			&reminder.ID,
			&dateStr,
			&reminder.Time,
			&reminder.Title,
			&reminder.Notes,
			&reminder.Color,
			&reminder.CreateAt,
			&reminder.UpdateAt,
		)
		if err != nil {
			return nil, err
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, err
		}
		reminder.Date = date

		reminders = append(reminders, reminder)
	}

	return reminders, rows.Err()
}

func (s *SQLiteStore) Count() (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM reminders").Scan(&count)
	return count, err
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
