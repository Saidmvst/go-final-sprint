package api

import (
	"net/http"
	"time"

	"github.com/Saidmvst/go-final-sprint/pkg/db"
)

func nextdateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	date := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	if nowStr == "" {
		nowStr = time.Now().Format("20060102")
	}

	now, err := time.Parse("20060102", nowStr)
	if err != nil {
		errorResponse(w, "Неверный формат даты now")
		return
	}

	nextDate, err := db.NextDate(now, date, repeat)
	if err != nil {
		errorResponse(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(nextDate))
}
