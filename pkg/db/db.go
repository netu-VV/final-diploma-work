package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

// DB глобальная переменная для хранения соединения с базой данных
var DB *sql.DB

// schema содержит SQL команды для создания таблицы
const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL,
    title VARCHAR(128) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128)
);`

// indexSchema содержит SQL команду для создания индекса
const indexSchema = `
CREATE INDEX idx_date ON scheduler(date);`

// GetDBPath возвращает путь к файлу базы данных
func GetDBPath() string {
	// Проверяем переменную окружения TODO_DBFILE
	if envDBFile := os.Getenv("TODO_DBFILE"); envDBFile != "" {
		log.Printf("Используется путь к БД из переменной окружения TODO_DBFILE: %s", envDBFile)
		return envDBFile
	}

	// Путь по умолчанию
	log.Printf("Используется путь к БД по умолчанию: scheduler.db")
	return "scheduler.db"
}

// Init инициализирует базу данных
func Init() error {
	dbFile := GetDBPath()

	// Проверяем существование файла БД
	_, err := os.Stat(dbFile)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("ошибка проверки файла БД: %v", err)
	}

	dbExists := err == nil

	// Открываем соединение с БД
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия БД: %v", err)
	}

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ошибка подключения к БД: %v", err)
	}

	// Если БД не существовала, создаем таблицу
	if !dbExists {
		log.Printf("Файл %s не найден. Создаем новую базу данных.", dbFile)
		if err := createSchema(db); err != nil {
			return err
		}
		log.Printf("База данных и таблица scheduler созданы успешно.")
	} else {
		log.Printf("База данных %s найдена.", dbFile)
	}

	// Сохраняем соединение в глобальной переменной
	DB = db
	return nil
}

// createSchema создает таблицу и индекс
func createSchema(db *sql.DB) error {
	// Создаем таблицу
	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы: %v", err)
	}

	// Создаем индекс
	_, err = db.Exec(indexSchema)
	if err != nil {
		return fmt.Errorf("ошибка создания индекса: %v", err)
	}

	return nil
}

// Close закрывает соединение с базой данных
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
