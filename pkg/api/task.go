package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/netu-VV/final-diploma-work/pkg/db"
)

// TaskResponse представляет ответ API для операций с задачами
type TaskResponse struct {
	ID    string `json:"id,omitempty"` // строка вместо int64
	Error string `json:"error,omitempty"`
}

// EmptyResponse представляет пустой успешный ответ
type EmptyResponse struct{}

// TaskHandler обрабатывает все запросы к /api/task
func TaskHandler(w http.ResponseWriter, r *http.Request) {
	setupCORSHeaders(w)

	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeErrorJSON(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// getTaskHandler обрабатывает GET запросы для получения задачи по ID
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, valid := parseAndValidateID(r)
	if !valid {
		writeErrorJSON(w, id, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeErrorJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, task, http.StatusOK)
	log.Printf("Задача получена: id=%s", id)
}

// deleteTaskHandler обрабатывает DELETE запросы для удаления задачи
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, valid := parseAndValidateID(r)
	if !valid {
		writeErrorJSON(w, id, http.StatusBadRequest)
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeErrorJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Задача удалена: id=%s", id)
	writeJSON(w, EmptyResponse{}, http.StatusOK)
}

// updateTaskHandler обрабатывает PUT запросы для обновления задачи
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		log.Printf("Ошибка десериализации JSON: %v", err)
		writeErrorJSON(w, fmt.Sprintf("Ошибка формата JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Проверяем наличие ID
	if task.ID == "" {
		writeErrorJSON(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	// Используем общую валидацию
	if errorMsg, valid := validateTaskFields(task.Title, task.Repeat); !valid {
		writeErrorJSON(w, errorMsg, http.StatusBadRequest)
		return
	}

	// Обрабатываем дату
	if err := processTaskDate(&task); err != nil {
		writeErrorJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Обновляем задачу в базе данных
	if err := db.UpdateTask(&task); err != nil {
		log.Printf("Ошибка обновления задачи в БД: %v", err)
		writeErrorJSON(w, fmt.Sprintf("Ошибка базы данных: %v", err), http.StatusBadRequest)
		return
	}

	log.Printf("Задача обновлена: id=%s, date=%s, title=%s", task.ID, task.Date, task.Title)
	writeJSON(w, EmptyResponse{}, http.StatusOK)
}
