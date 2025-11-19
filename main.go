package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

// Entry - структура для записи в дневнике
type Entry struct {
	ID        int
	Title     string
	Content   string
	CreatedAt time.Time
}

// connectDB - функция для подключения к базе данных
func connectDB() (*sql.DB, error) {
	// Получаем настройки из переменных окружения
	// Если переменная не задана, используем значение по умолчанию
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "mypassword")
	dbname := getEnv("DB_NAME", "diary")

	// Формируем строку подключения
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Проверяем соединение
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("✅ Успешно подключились к базе данных!")
	return db, nil
}

// getEnv - вспомогательная функция для получения переменной окружения
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// createEntry - функция для создания новой записи
func createEntry(db *sql.DB, title, content string) error {
	query := `
        INSERT INTO entries (title, content, created_at)
        VALUES ($1, $2, $3)
    `

	_, err := db.Exec(query, title, content, time.Now())
	if err != nil {
		return fmt.Errorf("ошибка создания записи: %v", err)
	}

	fmt.Println("✅ Запись успешно создана!")
	return nil
}

// getAllEntries - функция для получения всех записей
func getAllEntries(db *sql.DB) ([]Entry, error) {
	query := `SELECT id, title, content, created_at FROM entries ORDER BY created_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []Entry

	for rows.Next() {
		var entry Entry
		err := rows.Scan(&entry.ID, &entry.Title, &entry.Content, &entry.CreatedAt)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

// deleteEntry - функция для удаления записи по ID
func deleteEntry(db *sql.DB, id int) error {
	query := `DELETE FROM entries WHERE id = $1`

	_, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("ошибка удаления записи: %v", err)
	}

	fmt.Println("✅ Запись успешно удалена!")
	return nil
}

func indexHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		entries, err := getAllEntries(db)
		if err != nil {
			http.Error(w, "Ошибка получения записей", http.StatusInternalServerError)
			log.Println("Ошибка", err)
			return
		}

		tmpl, err := template.ParseFiles("templates/index.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			log.Println("Ошибка:", err)
			return
		}
		tmpl.Execute(w, entries)
	}
}

func createHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")

		if title == "" || content == "" {
			http.Error(w, "Заголовок и содержимое обязательны", http.StatusBadRequest)
			return
		}

		err := createEntry(db, title, content)
		if err != nil {
			http.Error(w, "Ошибка создания записи", http.StatusInternalServerError)
			log.Println("Ошибка", err)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	}
}

// deleteHandler - обработчик удаления записи
func deleteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, что это POST запрос
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
			return
		}

		// Получаем ID из формы
		idStr := r.FormValue("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "Неверный ID", http.StatusBadRequest)
			return
		}

		// Удаляем запись
		err = deleteEntry(db, id)
		if err != nil {
			http.Error(w, "Ошибка удаления записи", http.StatusInternalServerError)
			log.Println("Ошибка:", err)
			return
		}

		// Перенаправляем на главную страницу
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// createTable - создаёт таблицу если её нет
func createTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS entries (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("ошибка создания таблицы: %v", err)
	}

	fmt.Println("✅ Таблица entries готова!")
	return nil
}

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	// Создаём таблицу если её нет
	err = createTable(db)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}

	fmt.Println("🚀 Дневник запущен!")

	// Регистрируем маршруты
	http.HandleFunc("/", indexHandler(db))
	http.HandleFunc("/create", createHandler(db))
	http.HandleFunc("/delete", deleteHandler(db))

	fmt.Println("🌐 Сервер доступен по адресу: http://localhost:8080")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
