package api

import (
	"net/http"

	"github.com/mrDen4/YP-go-final/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.GetTasks(50)
	if err != nil {
		writeJsonError(w, "Failed to get tasks", http.StatusInternalServerError)
		return
	}
	writeJson(w, TasksResp{Tasks: tasks})
}
