package api

import (
	"encoding/json"
	"net/http"

	"github.com/mrDen4/YP-go-final/pkg/db"
)

func taskDeleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"task id is required"}`, http.StatusBadRequest)
		return
	}

	_, err := db.GetTaskByID(id)
	if err != nil {
		http.Error(w, `{"error":"Failed to get task"}`, http.StatusInternalServerError)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		http.Error(w, `{"error":"Failed to delete task"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{})
}
