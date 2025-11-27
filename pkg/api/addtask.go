package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Saidmvst/go-final-sprint/pkg/db"
)

func errorResponse(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	data := map[string]string{"error": message}
	json.NewEncoder(w).Encode(data)
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		errorResponse(w, "ошибка декодирования JSON")
		return
	}
	if task.Title == "" {
		errorResponse(w, "не указан заголовок задачи")
		return
	}

	if task.Date == "" {
		task.Date = time.Now().Format("20060102")
	}

	// ВСЕГДА вычисляем следующую дату при наличии repeat
	if task.Repeat != "" {
		nextDate, err := db.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			errorResponse(w, "неверная дата")
			return
		}
		task.Date = nextDate
	} else {
		// Если нет repeat, проверяем что дата не в прошлом
		parsedDate, err := time.Parse("20060102", task.Date)
		if err != nil {
			errorResponse(w, "неправильный формат времени")
			return
		}
		if parsedDate.Before(time.Now()) {
			task.Date = time.Now().Format("20060102")
		}
	}

	id, err := db.AddTask(&task)
	if err != nil {
		errorResponse(w, "ошибка сохранения задачи")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id": id,
	})
}
