package handlers

import (
	"encoding/csv"
	"log"
	"net/http"
	"strconv"

	"Stage8/internal/middleware"
)

// ExportCSV выгружает все траты текущего пользователя в CSV-файл.
func (h *ExpenseHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	// Получаем все траты пользователя
	items, err := h.Repo.GetFiltered(userID, 0, "", "")
	if err != nil {
		log.Println("export error:", err)
		http.Error(w, "Ошибка чтения БД", http.StatusInternalServerError)
		return
	}

	// Устанавливаем заголовки
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="expenses.csv"`)

	// Записываем BOM (0xEF, 0xBB, 0xBF) для корректного отображения кириллицы в Excel
	w.Write([]byte{0xEF, 0xBB, 0xBF})

	writer := csv.NewWriter(w)
	writer.Comma = ';'
	defer writer.Flush()

	// Записываем шапку таблицы
	if err := writer.Write([]string{"ID", "Сумма", "Категория", "Описание", "Дата"}); err != nil {
		log.Println("csv write header error:", err)
		return
	}

	// Записываем строки с данными
	for _, e := range items {
		row := []string{
			strconv.Itoa(e.ID),
			strconv.FormatFloat(e.Amount, 'f', 2, 64),
			e.CategoryName,
			e.Description,
			e.Date,
		}
		if err := writer.Write(row); err != nil {
			log.Println("csv write row error:", err)
			return
		}
	}
}