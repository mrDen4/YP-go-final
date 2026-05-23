package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/mrDen4/YP-go-final/pkg/db"
)

func writeJson(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func writeJsonError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": message}); err != nil {
		log.Printf("Failed to encode JSON error response: %v", err)
	}
}

func checkDate(task *db.Task) error {
	now := time.Now()
	nowDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if task.Date == "" || task.Date == "today" {
		task.Date = nowDate.Format(DateFormat)
		return nil
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return err
	}
	tDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)

	if tDate.Before(nowDate) {
		if task.Repeat != "" {
			next, err := NextDate(nowDate, task.Date, task.Repeat)
			if err != nil {
				return err
			}
			task.Date = next
		} else {
			task.Date = nowDate.Format(DateFormat)
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJsonError(w, "Task is empty", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJsonError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJsonError(w, "Failed to add task", http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]int64{"id": id})
}
