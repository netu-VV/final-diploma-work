package nextdate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// NextDate вычисляет следующую дату для задачи в соответствии с правилом повторения
func NextDate(now time.Time, date string, repeat string) (string, error) {
	// Проверяем, что правило повторения не пустое
	if repeat == "" {
		return "", fmt.Errorf("пустое правило повторения")
	}

	// Парсим исходную дату
	startDate, err := time.Parse("20060102", date)
	if err != nil {
		return "", fmt.Errorf("некорректный формат даты: %s", date)
	}

	// Разбиваем правило на составляющие
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("пустое правило повторения")
	}

	// Обрабатываем разные типы правил повторения
	switch parts[0] {
	case "d":
		// Обработка дней
		return handleDailyRepeat(now, startDate, parts)
	case "y":
		// Обработка ежегодного повторения
		return handleYearlyRepeat(now, startDate)
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", repeat)
	}
}

// afterNow проверяет, что дата больше текущей (игнорируя время)
func AfterNow(date, now time.Time) bool {
	// Нормализуем даты (убираем время)
	dateNormalized := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	nowNormalized := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	return dateNormalized.After(nowNormalized)
}

// handleDailyRepeat обрабатывает повторение по дням
func handleDailyRepeat(now time.Time, startDate time.Time, parts []string) (string, error) {
	// Проверяем формат правила
	if len(parts) != 2 {
		return "", fmt.Errorf("неверный формат правила дней: требуется 'd <число>'")
	}

	// Извлекаем количество дней
	days, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("некорректное количество дней: %s", parts[1])
	}

	// Проверяем максимально допустимое количество дней
	if days <= 0 || days > 400 {
		return "", fmt.Errorf("количество дней должно быть от 1 до 400: %d", days)
	}

	// Вычисляем следующую дату
	date := startDate
	for {
		date = date.AddDate(0, 0, days)
		if AfterNow(date, now) {
			break
		}
	}

	return date.Format("20060102"), nil
}

// handleYearlyRepeat обрабатывает ежегодное повторение
func handleYearlyRepeat(now time.Time, startDate time.Time) (string, error) {
	// Вычисляем следующую дату
	date := startDate
	for {
		date = date.AddDate(1, 0, 0)
		if AfterNow(date, now) {
			break
		}
	}

	// Обрабатываем специальный случай для 29 февраля
	result := handleLeapYear(date, startDate)
	return result.Format("20060102"), nil
}

// handleLeapYear обрабатывает специальный случай для 29 февраля
func handleLeapYear(date, originalDate time.Time) time.Time {
	// Если исходная дата была 29 февраля
	if originalDate.Month() == 2 && originalDate.Day() == 29 {
		// Проверяем, существует ли 29 февраля в целевом году
		feb29 := time.Date(date.Year(), 2, 29, 0, 0, 0, 0, time.UTC)
		if feb29.Month() == 2 && feb29.Day() == 29 {
			return feb29
		}
		// Если 29 февраля не существует, используем 1 марта
		return time.Date(date.Year(), 3, 1, 0, 0, 0, 0, time.UTC)
	}
	return date
}
