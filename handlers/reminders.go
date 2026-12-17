package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/prosite-id/demo-kalender-backend/models"
	"github.com/prosite-id/demo-kalender-backend/storage"
)

type RemindersHandler struct {
	store *storage.ReminderStore
}

func NewRemindersHandler(store *storage.ReminderStore) *RemindersHandler {
	return &RemindersHandler{store: store}
}

type AddReminderRequest struct {
	Date    string `json:"date"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type AddReminderResponse struct {
	Success bool             `json:"success"`
	Data    *models.Reminder `json:"data,omitempty"`
	Error   string           `json:"error,omitempty"`
}

type GetRemindersResponse struct {
	Success bool              `json:"success"`
	Data    []*models.Reminder `json:"data,omitempty"`
	Error   string            `json:"error,omitempty"`
}

func isValidDate(date string) bool {
	pattern := `^\d{4}-\d{2}-\d{2}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(date)
}

func (h *RemindersHandler) HandleAddReminder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	var req AddReminderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   "Invalid request body",
		})
		return
	}

	if req.Date == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   "Date is required",
		})
		return
	}

	if !isValidDate(req.Date) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   "Invalid date format, expected YYYY-MM-DD",
		})
		return
	}

	if req.Title == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   "Title is required",
		})
		return
	}

	reminder, err := h.store.AddReminder(req.Date, req.Title, req.Content)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(AddReminderResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(AddReminderResponse{
		Success: true,
		Data:    reminder,
	})
}

func (h *RemindersHandler) HandleGetReminders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(GetRemindersResponse{
			Success: false,
			Error:   "Method not allowed",
		})
		return
	}

	date := r.URL.Query().Get("date")

	if date == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(GetRemindersResponse{
			Success: false,
			Error:   "Date parameter is required",
		})
		return
	}

	if !isValidDate(date) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(GetRemindersResponse{
			Success: false,
			Error:   "Invalid date format, expected YYYY-MM-DD",
		})
		return
	}

	reminders := h.store.GetRemindersByDate(date)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(GetRemindersResponse{
		Success: true,
		Data:    reminders,
	})
}
