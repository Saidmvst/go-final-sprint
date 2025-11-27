package api

import (
	"encoding/json"
	"net/http"

	"github.com/Saidmvst/go-final-sprint/pkg/db"
)

type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse(w, "Метод не поддерживается")
		return
	}

	tasks, err := db.GetTasks(50)
	if err != nil {
		errorResponse(w, "Ошибка получения задач")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	response := TasksResponse{
		Tasks: tasks,
	}
	json.NewEncoder(w).Encode(response)
}
