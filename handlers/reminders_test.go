package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/prosite-id/demo-kalender-backend/storage"
)

func TestHandleAddReminder_Success(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	req := AddReminderRequest{
		Date:    "2027-01-15",
		Title:   "Team Meeting",
		Content: "Quarterly sync",
	}
	body, _ := json.Marshal(req)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.True(t, resp.Success)
	assert.NotNil(t, resp.Data)
	assert.Equal(t, "2027-01-15", resp.Data.Date)
	assert.Equal(t, "Team Meeting", resp.Data.Title)
	assert.Equal(t, "Quarterly sync", resp.Data.Content)
	assert.NotEmpty(t, resp.Data.ID)
}

func TestHandleAddReminder_InvalidMethod(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders", nil)
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Method not allowed")
}

func TestHandleAddReminder_MissingDate(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	req := AddReminderRequest{
		Title:   "Event",
		Content: "Description",
	}
	body, _ := json.Marshal(req)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Date is required")
}

func TestHandleAddReminder_InvalidDateFormat(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	req := AddReminderRequest{
		Date:    "15/01/2027",
		Title:   "Event",
		Content: "Description",
	}
	body, _ := json.Marshal(req)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Invalid date format")
}

func TestHandleAddReminder_MissingTitle(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	req := AddReminderRequest{
		Date:    "2027-01-15",
		Content: "Description",
	}
	body, _ := json.Marshal(req)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Title is required")
}

func TestHandleAddReminder_InvalidJSON(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.HandleAddReminder(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp AddReminderResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Invalid request body")
}

func TestHandleGetReminders_Success(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	store.AddReminder("2027-01-15", "Event 1", "Content 1")
	store.AddReminder("2027-01-15", "Event 2", "Content 2")

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders?date=2027-01-15", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.True(t, resp.Success)
	require.Equal(t, 2, len(resp.Data))
	assert.Equal(t, "Event 1", resp.Data[0].Title)
	assert.Equal(t, "Event 2", resp.Data[1].Title)
}

func TestHandleGetReminders_Empty(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders?date=2027-01-15", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.True(t, resp.Success)
	assert.Equal(t, 0, len(resp.Data))
}

func TestHandleGetReminders_InvalidMethod(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodPost, "/reminders?date=2027-01-15", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Method not allowed")
}

func TestHandleGetReminders_MissingDateParameter(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Date parameter is required")
}

func TestHandleGetReminders_InvalidDateFormat(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders?date=15/01/2027", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "Invalid date format")
}

func TestHandleGetReminders_MultipleRemindersPerDate(t *testing.T) {
	store := storage.NewReminderStore()
	handler := NewRemindersHandler(store)

	r1, _ := store.AddReminder("2027-02-10", "Morning standup", "Team sync")
	r2, _ := store.AddReminder("2027-02-10", "Lunch meeting", "1:1")
	r3, _ := store.AddReminder("2027-02-10", "Sprint review", "Show and tell")

	httpReq := httptest.NewRequest(http.MethodGet, "/reminders?date=2027-02-10", nil)
	w := httptest.NewRecorder()

	handler.HandleGetReminders(w, httpReq)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp GetRemindersResponse
	json.NewDecoder(w.Body).Decode(&resp)
	assert.True(t, resp.Success)
	require.Equal(t, 3, len(resp.Data))
	assert.Equal(t, r1.ID, resp.Data[0].ID)
	assert.Equal(t, r2.ID, resp.Data[1].ID)
	assert.Equal(t, r3.ID, resp.Data[2].ID)
}
