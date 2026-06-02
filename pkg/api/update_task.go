package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mrDen4/YP-go-final/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var updatedTask db.Task

	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(w, `{"error":"Invalid JSON format"}`, http.StatusBadRequest)
		return
	}

	if id == "" {
		id = updatedTask.ID
	}

	if id == "" {
		http.Error(w, `{"error":"task id is required"}`, http.StatusBadRequest)
		return
	}

	existingTask, err := db.GetTaskByID(id)
	if err != nil {
		http.Error(w, `{"error":"Failed to get task"}`, http.StatusInternalServerError)
		return
	}
	if existingTask == nil {
		http.Error(w, `{"error":"Task not found"}`, http.StatusNotFound)
		return
	}

	if updatedTask.Title == "" {
		http.Error(w, `{"error":"Title is required"}`, http.StatusBadRequest)
		return
	}

	// Валидация даты
	if updatedTask.Date != "" {
		_, err := time.Parse("20060102", updatedTask.Date)
		if err != nil {
			http.Error(w, `{"error":"Invalid date format"}`, http.StatusBadRequest)
			return
		}
	}

	if updatedTask.Repeat != "" {
		if !isValidRepeatRule(updatedTask.Repeat) {
			http.Error(w, `{"error":"Invalid repeat rule"}`, http.StatusBadRequest)
			return
		}
	}

	updatedTask.ID = id

	if err := db.UpdateTask(&updatedTask); err != nil {
		http.Error(w, `{"error":"Failed to update task"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{})
}

func isValidRepeatRule(rule string) bool {
	if rule == "" {
		return true
	}

	if strings.HasPrefix(rule, "d ") {
		daysStr := strings.TrimPrefix(rule, "d ")
		var days int
		_, err := fmt.Sscanf(daysStr, "%d", &days)
		if err != nil {
			return false
		}
		return days > 0
	}

	if rule == "y" {
		return true
	}

	if strings.HasPrefix(rule, "w ") {
		daysStr := strings.TrimPrefix(rule, "w ")
		days := strings.Split(daysStr, ",")
		for _, day := range days {
			var dayNum int
			_, err := fmt.Sscanf(day, "%d", &dayNum)
			if err != nil {
				return false
			}
			if dayNum < 1 || dayNum > 7 {
				return false
			}
		}
		return true
	}

	if strings.HasPrefix(rule, "m ") {
		parts := strings.Split(rule, " ")
		if len(parts) != 3 {
			return false
		}
		days := strings.Split(parts[1], ",")
		for _, day := range days {
			var dayNum int
			_, err := fmt.Sscanf(day, "%d", &dayNum)
			if err != nil {
				return false
			}
			if dayNum < 1 || dayNum > 31 {
				return false
			}
		}
		months := strings.Split(parts[2], ",")
		for _, month := range months {
			var monthNum int
			_, err := fmt.Sscanf(month, "%d", &monthNum)
			if err != nil {
				return false
			}
			if monthNum < 1 || monthNum > 12 {
				return false
			}
		}
		return true
	}

	return false
}
