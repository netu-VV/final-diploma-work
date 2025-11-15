package api

import (
	"fmt"
	"net/http"

	"github.com/netu-VV/final-diploma-work/pkg/db"
)

// TasksResponse представляет ответ API для списка задач
type TasksResponse struct {
	Tasks []*db.Task `json:"tasks"`
}

// TasksHandler обработчик для /api/tasks
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	setupCORSHeaders(w)

	if r.Method != http.MethodGet {
		writeErrorJSON(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Получаем задачи из базы данных (ограничение 50 задач)
	tasks, err := db.Tasks(50)
	if err != nil {
		writeErrorJSON(w, fmt.Sprintf("Ошибка базы данных: %v", err), http.StatusInternalServerError)
		return
	}

	// Возвращаем список задач
	writeJSON(w, TasksResponse{Tasks: tasks}, http.StatusOK)
}
