package server

import (
	"fmt"
	"net/http"

	"github.com/Saidmvst/go-final-sprint/pkg/api"
	"github.com/Saidmvst/go-final-sprint/pkg/db"
)

func Run() error {
	port := 7540
	// Инициализируем базу.
	if err := db.Init("scheduler.db"); err != nil {
		return err
	}
	api.Init()

	http.Handle("/", http.FileServer(http.Dir("web")))
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}
