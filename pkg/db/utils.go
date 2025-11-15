package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

// parseTaskID парсит строковый ID в int64
func parseTaskID(id string) (int64, error) {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("некорректный идентификатор задачи")
	}
	return taskID, nil
}

// checkRowsAffected проверяет, что операция затронула строки
func checkRowsAffected(res sql.Result, operation string) error {
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена (операция: %s)", operation)
	}
	return nil
}

// formatTaskID конвертирует int64 ID в строку
func formatTaskID(id int64) string {
	return strconv.FormatInt(id, 10)
}
