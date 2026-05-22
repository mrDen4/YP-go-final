package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/mrDen4/YP-go-final/pkg/db"
)

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"task id is required"}`, http.StatusBadRequest)
		return
	}

	task, err := db.GetTaskByID(id)
	if err != nil {
		http.Error(w, `{"error":"Failed to get task"}`, http.StatusInternalServerError)
		return
	}
	if task == nil {
		http.Error(w, `{"error":"Task not found"}`, http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			http.Error(w, `{"error":"Failed to delete task"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{})
		return
	}

	currentDate, err := time.Parse("20060102", task.Date)
	if err != nil {
		http.Error(w, `{"error":"Invalid date format"}`, http.StatusBadRequest)
		return
	}

	nextDate, err := NextDate(currentDate, task.Date, task.Repeat)
	if err != nil {
		http.Error(w, `{"error":"Failed to calculate next date"}`, http.StatusInternalServerError)
		return
	}

	if err := db.UpdateTaskDate(id, nextDate); err != nil {
		http.Error(w, `{"error":"Failed to update task date"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{})
}
