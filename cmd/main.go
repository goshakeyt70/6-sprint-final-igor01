package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	// инициализация логгера для вывода событий в стандартный поток (Stdout)
	logger := log.New(os.Stdout, "CONVERTER_TEXT_MORSE:", log.Ldate|log.Ltime|log.Lshortfile)

	// настройка порта через переменную окружения или использование
	// значения по умолчанию
	port := os.Getenv("MY_SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	logger.Printf("application configuration loaded: target port:%s", port)

	// сборка и запуск экземпляра сервера
	srv := server.NewServer(logger, port)

	// Start блокирует выполнение до возникновения критической ошибки
	if err := srv.Start(); err != nil {
		logger.Fatal(fmt.Errorf("failed to start application instance: %w", err))
	}
}
