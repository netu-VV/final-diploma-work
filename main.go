package main

import (
	"log"

	"github.com/netu-VV/final-diploma-work/pkg/db"
	"github.com/netu-VV/final-diploma-work/pkg/server"
)

func main() {
	// Инициализируем базу данных
	if err := db.Init(); err != nil {
		log.Fatal("Ошибка инициализации базы данных:", err)
	}
	defer db.Close()

	// Создаем и запускаем сервер
	srv := server.New()

	log.Printf("Запуск приложения...")
	if err := srv.Start(); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
