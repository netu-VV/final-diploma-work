package db

import (
	"database/sql"
	"fmt"
)

// Task представляет задачу в базе данных
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`    // формат YYYYMMDD
	Title   string `json:"title"`   // обязательное поле
	Comment string `json:"comment"` // может быть пустым
	Repeat  string `json:"repeat"`  // правила повторений (макс 128 символов)
}

// AddTask добавляет задачу в базу данных и возвращает ID
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*Task, error) {
	taskID, err := parseTaskID(id)
	if err != nil {
		return nil, err
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	var task Task
	var dbID int64
	err = DB.QueryRow(query, taskID).Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("задача не найдена")
		}
		return nil, err
	}

	task.ID = formatTaskID(dbID)
	return &task, nil
}

// UpdateTask обновляет задачу
func UpdateTask(task *Task) error {
	taskID, err := parseTaskID(task.ID)
	if err != nil {
		return err
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, taskID)
	if err != nil {
		return err
	}

	return checkRowsAffected(res, "update")
}

// DeleteTask удаляет задачу по ID
func DeleteTask(id string) error {
	taskID, err := parseTaskID(id)
	if err != nil {
		return err
	}

	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := DB.Exec(query, taskID)
	if err != nil {
		return err
	}

	return checkRowsAffected(res, "delete")
}

// UpdateTaskDate обновляет только дату задачи
func UpdateTaskDate(id string, newDate string) error {
	taskID, err := parseTaskID(id)
	if err != nil {
		return err
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	res, err := DB.Exec(query, newDate, taskID)
	if err != nil {
		return err
	}

	return checkRowsAffected(res, "update date")
}

// Tasks возвращает список задач отсортированный по дате
func Tasks(limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`

	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*Task
	for rows.Next() {
		var id int64
		var date, title, comment, repeat string

		err := rows.Scan(&id, &date, &title, &comment, &repeat)
		if err != nil {
			return nil, err
		}

		task := &Task{
			ID:      formatTaskID(id),
			Date:    date,
			Title:   title,
			Comment: comment,
			Repeat:  repeat,
		}
		tasks = append(tasks, task)
	}

	// Если задач нет, возвращаем пустой слайс вместо nil
	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}
