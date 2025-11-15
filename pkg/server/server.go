package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

// Server представляет HTTP сервер
type Server struct {
	port int
}

// Task представляет задачу в базе данных
type Task struct {
	ID      int    `json:"id"`
	Date    string `json:"date"` // формат YYYYMMDD
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"` // правила повторений (макс 128 символов)
}

// New создает новый экземпляр сервера
func New() *Server {
	return &Server{
		port: getPort(),
	}
}

// Start запускает HTTP сервер
func (s *Server) Start() error {
	// Настройка файлового сервера для обслуживания статических файлов из папки web
	http.Handle("/", http.FileServer(http.Dir("./web")))

	log.Printf("Сервер запущен на порту %d", s.port)
	log.Printf("Доступен по адресу: http://localhost:%d", s.port)
	log.Printf("Обслуживает файлы из директории: ./web")
	log.Printf("База данных: scheduler.db")

	return http.ListenAndServe(fmt.Sprintf(":%d", s.port), nil)
}

// getPort определяет порт для сервера
func getPort() int {
	envPort := os.Getenv("TODO_PORT")

	switch {
	case envPort == "":
		// Переменная окружения не установлена
		log.Printf("Переменная TODO_PORT не установлена. Используется порт по умолчанию: %d", 7540)
		return 7540

	default:
		// Пытаемся преобразовать значение в число
		port, err := strconv.Atoi(envPort)
		if err != nil {
			log.Printf("Ошибка преобразования порта '%s': %v. Используется порт по умолчанию.", envPort, err)
			return 7540
		}

		// Проверяем валидность диапазона порта
		switch {
		case port > 0 && port < 65536:
			log.Printf("Используется порт из переменной окружения TODO_PORT: %d", port)
			return port
		default:
			log.Printf("Некорректный порт из переменной TODO_PORT: %d. Используется порт по умолчанию.", port)
			return 7540
		}
	}
}
