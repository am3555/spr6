package main

import (
    "log"
	"os"
   
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
    // Создаем логгер
    logger := log.New(os.Stderr, "app: ", log.LstdFlags)

    // Создаем сервер с помощью функции NewServer из пакета server
    srv := server.NewServer(logger)

    // Запускаем сервер
    err := srv.Server.ListenAndServe()
    if err != nil {
        // Если возникает ошибка при запуске сервера, выводим её с помощью логгера на уровне Fatal
        logger.Fatal("Error starting server: ", err)
    }
} 