package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"Stage8/internal/handlers"
	"Stage8/internal/middleware"
	"Stage8/internal/repository"
)

func main() {
	// 1. Чтение конфигурации из переменных окружения (.env)
	// Если переменная не задана, используем значения по умолчанию.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "expenses.db"
	}

	// 2. Подключение к БД
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatal("sql.Open:", err)
	}
	defer db.Close()

	// 3. Миграции
	if err := runMigrations(db); err != nil {
		log.Fatal("миграции:", err)
	}

	// 4. Репозитории
	expenseRepo := repository.NewExpenseRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	userRepo := repository.NewUserRepository(db)
	statsRepo := repository.NewStatsRepository(db)

	// 5. Обработчики
	expenseHandler := &handlers.ExpenseHandler{
		Repo:    expenseRepo,
		CatRepo: categoryRepo,
	}
	authHandler := &handlers.AuthHandler{
		Users: userRepo,
		DB:    db,
	}
	statsHandler := &handlers.StatsHandler{
		Repo: statsRepo,
	}

	// 6. Маршрутизатор
	mux := http.NewServeMux()

	// Публичные маршруты
	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/logout", authHandler.Logout)

	// Защищённые маршруты (обёрнутые в middleware)
	protected := func(h http.HandlerFunc) http.HandlerFunc {
		return middleware.Logging(
			middleware.Recover(
				middleware.RequireAuth(db, h),
			),
		)
	}

	// Траты
	mux.HandleFunc("/expenses", protected(expenseHandler.List))
	mux.HandleFunc("/expenses/add", protected(expenseHandler.Add))
	mux.HandleFunc("/expenses/edit", protected(expenseHandler.EditForm))
	mux.HandleFunc("/expenses/update", protected(expenseHandler.Update))
	mux.HandleFunc("/expenses/delete", protected(expenseHandler.Delete))

	// ЭКСПОРТ В CSV
	mux.HandleFunc("/export/csv", protected(expenseHandler.ExportCSV))

	// Статистика
	mux.HandleFunc("/stats", protected(statsHandler.Page))
	mux.HandleFunc("/api/stats/by-category", protected(statsHandler.ByCategory))
	mux.HandleFunc("/api/stats/by-month", protected(statsHandler.ByMonth))

	// Статика и корень
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// 7. Запуск
	log.Printf("Сервер запущен на http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("ListenAndServe:", err)
	}
}

// runMigrations создаёт таблицы.
func runMigrations(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		amount REAL NOT NULL,
		description TEXT NOT NULL,
		date TEXT NOT NULL
	)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`INSERT OR IGNORE INTO categories (name) VALUES 
		('Еда'), ('Транспорт'), ('Жильё'), ('Развлечения'), ('Прочее')`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id)`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL
	)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sessions (
		session_id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id),
		expires_at DATETIME NOT NULL
	)`)
	if err != nil {
		return err
	}

	_, err = db.Exec(`ALTER TABLE expenses ADD COLUMN user_id INTEGER REFERENCES users(id)`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column name") {
		return err
	}

	return nil
}