package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/netu-VV/final-diploma-work/pkg/db"
	"github.com/netu-VV/final-diploma-work/pkg/nextdate"
)

// writeJSON записывает JSON ответ
func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка кодирования JSON: %v", err)
		http.Error(w, "Ошибка формирования ответа", http.StatusInternalServerError)
	}
}

// writeErrorJSON универсальная функция для отправки ошибок
func writeErrorJSON(w http.ResponseWriter, message string, statusCode int) {
	writeJSON(w, TaskResponse{Error: message}, statusCode)
}

// validateTaskFields проверяет общие поля задачи
func validateTaskFields(title, repeat string) (string, bool) {
	if title == "" {
		return "Не указан заголовок задачи", false
	}

	if len(title) > MaxTitleLength {
		return fmt.Sprintf("Заголовок слишком длинный (максимум %d символов)", MaxTitleLength), false
	}

	if len(repeat) > MaxRepeatLength {
		return fmt.Sprintf("Правило повторения слишком длинное (максимум %d символов)", MaxRepeatLength), false
	}

	return "", true
}

// parseAndValidateID парсит и валидирует ID из параметров запроса
func parseAndValidateID(r *http.Request) (string, bool) {
	id := r.FormValue("id")
	if id == "" {
		return "Не указан идентификатор задачи", false
	}
	return id, true
}

// setupCORSHeaders настраивает CORS заголовки
func setupCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
}

// parseNowParameter выносит парсинг параметра now в отдельную функцию
func parseNowParameter(nowParam string) (time.Time, error) {
	if nowParam != "" {
		parsedNow, err := time.Parse(DateFormat, nowParam)
		if err != nil {
			return time.Time{}, fmt.Errorf("некорректный формат параметра now: %s", nowParam)
		}
		return parsedNow, nil
	}
	return time.Now(), nil
}

// afterNow проверяет, что дата больше текущей (игнорируя время)
func AfterNow(date, now time.Time) bool {
	dateNormalized := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	nowNormalized := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return dateNormalized.After(nowNormalized)
}

// processTaskDate обрабатывает и валидирует дату задачи
func processTaskDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(DateFormat)

	// Если дата не указана, используем сегодняшнюю
	if task.Date == "" {
		task.Date = today
		return nil
	}

	// Проверяем формат даты
	parsedDate, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("некорректный формат даты: %s", task.Date)
	}

	// Если дата в прошлом или сегодня
	if !AfterNow(parsedDate, now) {
		// Всегда используем сегодняшнюю дату для задач в прошлом
		task.Date = today
	}

	// Проверяем правило повторения (если указано)
	if task.Repeat != "" {
		_, err := nextdate.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %v", err)
		}
	}

	return nil
}
