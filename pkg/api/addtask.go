package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/netu-VV/final-diploma-work/pkg/db"
)

// addTaskHandler обрабатывает POST запросы для добавления задач
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	setupCORSHeaders(w)

	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		log.Printf("Ошибка десериализации JSON: %v", err)
		writeErrorJSON(w, fmt.Sprintf("Ошибка формата JSON: %v", err), http.StatusBadRequest)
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

	// Добавляем задачу в базу данных
	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("Ошибка добавления задачи в БД: %v", err)
		writeErrorJSON(w, fmt.Sprintf("Ошибка базы данных: %v", err), http.StatusInternalServerError)
		return
	}

	idStr := strconv.FormatInt(id, 10)
	log.Printf("Задача добавлена: id=%s, date=%s, title=%s", idStr, task.Date, task.Title)
	writeJSON(w, TaskResponse{ID: idStr}, http.StatusOK)
}
