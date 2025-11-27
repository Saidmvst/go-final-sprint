package main

import (
	"log"

	"github.com/Saidmvst/go-final-sprint/pkg/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
