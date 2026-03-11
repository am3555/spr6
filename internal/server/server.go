package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server представляет структуру сервера.
type Server struct {
	Logger *log.Logger
	Server http.Server
}

// NewServer создаёт новый экземпляр сервера с заданным логиром.
func NewServer(logger *log.Logger) *Server {
	// Создаём новый роутер
	router := http.NewServeMux()

	// Регистрируем обработчики маршрутов
	router.HandleFunc("/", handlers.HtmlHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	// Инициализируем сервер
	server := &Server{
		Logger: logger,
		Server: http.Server{
			Addr:         ":8080",
			Handler:      router,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	return server
}

