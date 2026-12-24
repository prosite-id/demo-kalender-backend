package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

const meeting = `{"date":"2027-03-03","time":"08:00","title":"Rapat tim","notes":"Bahas promo","color":"#ef4444"}`

func openStore(t *testing.T, path string) *SQLiteStore {
	t.Helper()
	store, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func newAPI(t *testing.T) http.Handler {
	t.Helper()
	return routes(NewReminderService(openStore(t, filepath.Join(t.TempDir(), "reminders.db"))))
}

func call(api http.Handler, method, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest(method, "/api/reminders", strings.NewReader(body)))
	return rec
}

func list(t *testing.T, api http.Handler) []map[string]any {
	t.Helper()
	rec := call(api, http.MethodGet, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status %d: %s", rec.Code, rec.Body)
	}
	var reminders []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &reminders); err != nil {
		t.Fatalf("list: %v", err)
	}
	return reminders
}

func TestAPIEmptyListIsAnArray(t *testing.T) {
	rec := call(newAPI(t), http.MethodGet, "")
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != "[]" {
		t.Fatalf("got %d %q, want 200 []", rec.Code, got)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestAPIAddAnswersWithTheReminder(t *testing.T) {
	rec := call(newAPI(t), http.MethodPost, meeting)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	want := `{"id":1,"date":"2027-03-03","time":"08:00","title":"Rapat tim","notes":"Bahas promo","color":"#ef4444"}`
	if got := strings.TrimSpace(rec.Body.String()); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestAPIListIsInOrderOfDateThenTime(t *testing.T) {
	api := newAPI(t)
	for _, r := range [][3]string{
		{"2027-12-31", "09:00", "d"}, {"2027-03-03", "10:00", "c"}, {"2027-03-03", "", "a"}, {"2027-03-03", "08:00", "b"},
	} {
		body := fmt.Sprintf(`{"date":%q,"time":%q,"title":%q,"notes":"","color":"#3b82f6"}`, r[0], r[1], r[2])
		if rec := call(api, http.MethodPost, body); rec.Code != http.StatusCreated {
			t.Fatalf("add %s: %d %s", r[2], rec.Code, rec.Body)
		}
	}
	var titles []string
	for _, r := range list(t, api) {
		titles = append(titles, r["title"].(string))
	}
	if got := strings.Join(titles, ""); got != "abcd" {
		t.Errorf("order = %q, want abcd", got)
	}
}

func TestAPIRemindersSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reminders.db")
	first := openStore(t, path)
	if rec := call(routes(NewReminderService(first)), http.MethodPost, meeting); rec.Code != http.StatusCreated {
		t.Fatalf("add: %d %s", rec.Code, rec.Body)
	}
	first.Close()
	if got := list(t, routes(NewReminderService(openStore(t, path)))); len(got) != 1 || got[0]["title"] != "Rapat tim" {
		t.Errorf("after a restart: %v", got)
	}
}

func TestAPIRules(t *testing.T) {
	long := func(n int) string { return strings.Repeat("é", n) }
	with := func(field, value string) string {
		var r map[string]any
		if err := json.Unmarshal([]byte(meeting), &r); err != nil {
			t.Fatal(err)
		}
		r[field] = value
		body, _ := json.Marshal(r)
		return string(body)
	}
	accepted := map[string]string{
		"no time": with("time", ""), "last minute": with("time", "23:59"), "first day": with("date", "2027-01-01"), "last day": with("date", "2027-12-31"),
		"title of 100": with("title", long(100)), "notes of 500": with("notes", long(500)), "no notes": with("notes", ""),
		"no notes field": `{"date":"2027-03-03","title":"Rapat","color":"#ec4899"}`,
	}
	for name, body := range accepted {
		if rec := call(newAPI(t), http.MethodPost, body); rec.Code != http.StatusCreated {
			t.Errorf("%s: got %d %s, want 201", name, rec.Code, rec.Body)
		}
	}
	refused := map[string]string{
		"date that does not exist": with("date", "2027-02-29"), "another year": with("date", "2026-12-31"), "no date": with("date", ""),
		"date in another form": with("date", "3-3-2027"), "date with a time": with("date", "2027-03-03T00:00:00Z"),
		"hour 24": with("time", "24:00"), "minute 60": with("time", "08:60"), "one digit": with("time", "8:00"), "with a dot": with("time", "08.00"),
		"no title": with("title", ""), "title of spaces": with("title", "  \n "), "title of 101": with("title", long(101)),
		"notes of 501": with("notes", long(501)), "colour by name": with("color", "blue"), "no colour": with("color", ""),
		"not json": "halo", "empty": "", "a list": "[]", "null": "null", "two objects": meeting + meeting, "a number as title": `{"title":1}`,
		"over 4 KB": with("notes", strings.Repeat("a", 4100)), "over 4 KB of spaces": meeting + strings.Repeat(" ", 4100),
	}
	for name, body := range refused {
		api := newAPI(t)
		rec := call(api, http.MethodPost, body)
		var answer struct{ Error string }
		if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil || rec.Code != http.StatusBadRequest || answer.Error == "" {
			t.Errorf("%s: got %d %s, want 400 with an error", name, rec.Code, rec.Body)
		}
		if got := list(t, api); len(got) != 0 {
			t.Errorf("%s: was stored", name)
		}
	}
}

func TestAPITrimsTheTitle(t *testing.T) {
	rec := call(newAPI(t), http.MethodPost, `{"date":"2027-03-03","title":"  Rapat  ","color":"#3b82f6"}`)
	if !strings.Contains(rec.Body.String(), `"title":"Rapat"`) {
		t.Errorf("got %s", rec.Body)
	}
}

func TestAPIOtherMethods(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if rec := call(newAPI(t), method, meeting); rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, POST" {
			t.Errorf("%s: got %d, Allow %q", method, rec.Code, rec.Header().Get("Allow"))
		}
	}
}

func TestAPIDatabaseThatFailsIsAServerError(t *testing.T) {
	store := openStore(t, filepath.Join(t.TempDir(), "reminders.db"))
	api := routes(NewReminderService(store))
	store.Close()
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		rec := call(api, method, meeting)
		if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "sql") {
			t.Errorf("%s: got %d %s", method, rec.Code, rec.Body)
		}
	}
}

func TestDatabasePathFollowsDataDir(t *testing.T) {
	t.Setenv("DATA_DIR", "/data")
	if got := databasePath(); got != "/data/reminders.db" {
		t.Errorf("with DATA_DIR: %q", got)
	}
	t.Setenv("DATA_DIR", "")
	if got := databasePath(); got != "reminders.db" {
		t.Errorf("without DATA_DIR: %q", got)
	}
}
