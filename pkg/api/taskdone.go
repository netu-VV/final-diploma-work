package api

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/netu-VV/final-diploma-work/pkg/db"
	"github.com/netu-VV/final-diploma-work/pkg/nextdate"
)

// TaskDoneHandler обрабатывает POST запросы для отметки выполнения задач
func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	setupCORSHeaders(w)

	if r.Method != http.MethodPost {
		writeErrorJSON(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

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

	if err := processTaskCompletion(task); err != nil {
		writeErrorJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	log.Printf("Задача выполнена: id=%s, repeat=%s", id, task.Repeat)
	writeJSON(w, EmptyResponse{}, http.StatusOK)
}

// processTaskCompletion обрабатывает выполнение задачи
func processTaskCompletion(task *db.Task) error {
	now := time.Now()

	if task.Repeat == "" {
		// Одноразовая задача - удаляем
		if err := db.DeleteTask(task.ID); err != nil {
			return fmt.Errorf("ошибка удаления задачи: %v", err)
		}
	} else {
		// Периодическая задача - вычисляем следующую дату
		nextDate, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %v", err)
		}

		// Обновляем дату задачи
		if err := db.UpdateTaskDate(task.ID, nextDate); err != nil {
			return fmt.Errorf("ошибка обновления даты задачи: %v", err)
		}
	}

	return nil
}
