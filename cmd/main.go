package main

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stderr, "Morse-Converter", log.LstdFlags|log.Lmicroseconds)
	str := server.New(logger)

	if err := str.Start(); err != nil {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
