package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Saidmvst/go-final-sprint/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	default:
		errorResponse(w, "Метод не поддерживается")
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		errorResponse(w, "не указан id задачи")
		return
	}
	data, err := db.GetTask(id)
	if err != nil {
		errorResponse(w, "задача не найдена")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		errorResponse(w, "ошибка декодирования json")
		return
	}
	if task.ID == "" {
		errorResponse(w, "не указан id задачи")
		return
	}
	if task.Title == "" {
		errorResponse(w, "не указан заголовок задачи")
		return
	}

	if task.Date == "" {
		task.Date = time.Now().Format("20060102")
	}
	parsedDate, err := time.Parse("20060102", task.Date)
	if err != nil {
		errorResponse(w, "неправильный формат времени")
		return
	}

	// ВСЕГДА вычисляем следующую дату при наличии repeat
	if task.Repeat != "" {
		nextDate, err := db.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			errorResponse(w, "неверная дата")
			return
		}
		task.Date = nextDate // ← ИЗМЕНЯЕМ ДАТУ!
	} else if parsedDate.Before(time.Now()) {
		// Если нет repeat и дата в прошлом - сегодня
		task.Date = time.Now().Format("20060102")
	}

	err = db.UpdateTask(&task)
	if err != nil {
		errorResponse(w, "задача не найдена")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		errorResponse(w, "не указан id задачи")
		return
	}
	err := db.DoneTask(id)
	if err != nil {
		errorResponse(w, "ошибка выполнения задачи")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		errorResponse(w, "не указан id задачи")
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		errorResponse(w, "ошибка удаления задачи")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{})
}
