package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	calendarYear   = 2027
	maxBodyBytes   = 4 << 10
	maxTitleLength = 100
	maxNotesLength = 500
	dateLayout     = "2006-01-02"
)

// The colours the reminder form offers.
var reminderColors = []string{"#3b82f6", "#ef4444", "#10b981", "#8b5cf6", "#f97316", "#ec4899"}

var timePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// reminderJSON is a reminder as the pages send and receive it. Time is empty for a reminder without a time.
type reminderJSON struct {
	ID    int    `json:"id"`
	Date  string `json:"date"`
	Time  string `json:"time"`
	Title string `json:"title"`
	Notes string `json:"notes"`
	Color string `json:"color"`
}

func toJSON(r *Reminder) reminderJSON {
	return reminderJSON{ID: r.ID, Date: r.Date.Format(dateLayout), Time: r.Time, Title: r.Title, Notes: r.Notes, Color: r.Color}
}

// databasePath puts the database in DATA_DIR, the folder that survives an update, or in the working folder when it is not set.
func databasePath() string {
	return filepath.Join(os.Getenv("DATA_DIR"), "reminders.db")
}

func routes(service *ReminderService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthzHandler)
	mux.HandleFunc("/api/reminders", remindersHandler(service))
	mux.Handle("/", http.FileServer(http.Dir("./prototipe")))
	return mux
}

func remindersHandler(service *ReminderService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			reminders, err := service.ListReminders()
			if err != nil {
				log.Printf("list reminders: %v", err)
				writeError(w, http.StatusInternalServerError, "Pengingat tidak bisa dimuat. Coba lagi sebentar.")
				return
			}
			answer := make([]reminderJSON, 0, len(reminders))
			for _, reminder := range reminders {
				answer = append(answer, toJSON(reminder))
			}
			writeJSON(w, http.StatusOK, answer)
		case http.MethodPost:
			reminder, err := readReminder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			if err := service.AddReminder(reminder); err != nil {
				log.Printf("add reminder: %v", err)
				writeError(w, http.StatusInternalServerError, "Pengingat tidak bisa disimpan. Coba lagi sebentar.")
				return
			}
			writeJSON(w, http.StatusCreated, toJSON(reminder))
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "Metode tidak didukung.")
		}
	}
}

// readReminder reads and checks a new reminder. Its errors are shown to the user.
func readReminder(body io.Reader) (*Reminder, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, errors.New("Isi pengingat terlalu panjang.")
		}
		return nil, errors.New("Permintaan tidak terbaca.")
	}
	var in *reminderJSON
	if err := json.Unmarshal(data, &in); err != nil || in == nil {
		return nil, errors.New("Isi permintaan harus berupa satu pengingat dalam bentuk JSON.")
	}
	date, err := time.Parse(dateLayout, in.Date)
	if err != nil {
		return nil, errors.New("Tanggal tidak benar.")
	}
	if date.Year() != calendarYear {
		return nil, errors.New("Pengingat hanya dapat ditambahkan untuk tahun 2027.")
	}
	if in.Time != "" && !timePattern.MatchString(in.Time) {
		return nil, errors.New("Jam tidak benar.")
	}
	title, notes := strings.TrimSpace(in.Title), strings.TrimSpace(in.Notes)
	if title == "" {
		return nil, errors.New("Judul pengingat tidak boleh kosong.")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return nil, errors.New("Judul paling banyak 100 karakter.")
	}
	if utf8.RuneCountInString(notes) > maxNotesLength {
		return nil, errors.New("Catatan paling banyak 500 karakter.")
	}
	if !slices.Contains(reminderColors, in.Color) {
		return nil, errors.New("Warna penanda tidak dikenal.")
	}
	return &Reminder{Date: date, Time: in.Time, Title: title, Notes: notes, Color: in.Color}, nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write answer: %v", err)
	}
}
