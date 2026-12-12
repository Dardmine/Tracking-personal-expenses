package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"Stage7/internal/middleware"
	"Stage7/internal/models"
	"Stage7/internal/repository"
)

type ExpenseHandler struct {
	Repo    *repository.ExpenseRepository
	CatRepo *repository.CategoryRepository
}

var tmpl = template.Must(template.ParseGlob("web/templates/*.html"))

// List — отображение списка трат с фильтрами
func (h *ExpenseHandler) List(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	q := r.URL.Query()
	catID, _ := strconv.Atoi(q.Get("category_id"))
	from := q.Get("from")
	to := q.Get("to")

	items, err := h.Repo.GetFiltered(userID, catID, from, to)
	if err != nil {
		log.Println("repo error:", err)
		http.Error(w, "Ошибка чтения БД", http.StatusInternalServerError)
		return
	}
	
	cats, err := h.CatRepo.GetAll()
	if err != nil {
		log.Println("cat repo error:", err)
		http.Error(w, "Ошибка категорий", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"Items":      items,
		"Categories": cats,
		"Selected":   catID,
		"From":       from,
		"To":         to,
		"Form":       make(map[string]string), // пустая форма для шаблона
	}

	if err := tmpl.ExecuteTemplate(w, "layout_list", data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
	}
}

// Add — добавление траты с серверной валидацией (Вариант Б)
func (h *ExpenseHandler) Add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	
	userID := r.Context().Value(middleware.UserIDKey).(int)
	r.ParseForm()

	amountStr := r.FormValue("amount")
	amount, err := strconv.ParseFloat(amountStr, 64)

	// --- Валидация данных ---
	var formErr string
	if err != nil || amount <= 0 {
		formErr = "Сумма должна быть положительным числом"
	} else if r.FormValue("description") == "" {
		formErr = "Описание обязательно"
	} else if r.FormValue("date") == "" {
		formErr = "Дата обязательна"
	}

	// --- Если есть ошибка: рендерим страницу заново с текстом ошибки ---
	if formErr != "" {
		// Получаем данные, которые нужны для отрисовки страницы
		cats, _ := h.CatRepo.GetAll()
		items, _ := h.Repo.GetFiltered(userID, 0, "", "")

		data := map[string]interface{}{
			"Error":      formErr,      // Текст ошибки
			"Categories": cats,         // Список категорий для <select>
			"Items":      items,        // Список трат для таблицы
			"Selected":   0,
			"From":       "",
			"To":         "",
			"Form":       r.Form,       // Сохраненные данные формы
		}

		w.WriteHeader(http.StatusBadRequest)
		if err := tmpl.ExecuteTemplate(w, "layout_list", data); err != nil {
			log.Println("template error on validation:", err)
		}
		return
	}

	// --- Если ошибок нет: сохраняем в БД ---
	catID, _ := strconv.Atoi(r.FormValue("category_id"))
	
	err = h.Repo.Create(models.Expense{
		Amount:      amount,
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		CategoryID:  catID,
	}, userID)
	
	if err != nil {
		log.Println("create error:", err)
		http.Error(w, "Ошибка записи", http.StatusInternalServerError)
		return
	}
	
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// EditForm — форма редактирования траты
func (h *ExpenseHandler) EditForm(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	e, err := h.Repo.GetByID(id, userID)
	if err != nil {
		http.Error(w, "Не найдено", http.StatusNotFound)
		return
	}

	cats, _ := h.CatRepo.GetAll()
	
	data := map[string]interface{}{
		"Expense":    e,
		"Categories": cats,
	}

	if err := tmpl.ExecuteTemplate(w, "layout_edit", data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "Ошибка шаблона: "+err.Error(), http.StatusInternalServerError)
	}
}

// Update — сохранение изменений
// Update — сохранение изменений с валидацией
func (h *ExpenseHandler) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.Context().Value(middleware.UserIDKey).(int)

	r.ParseForm()
	id, _ := strconv.Atoi(r.FormValue("id"))
	amountStr := r.FormValue("amount")
	amount, err := strconv.ParseFloat(amountStr, 64)
	catID, _ := strconv.Atoi(r.FormValue("category_id"))
	description := r.FormValue("description")
	date := r.FormValue("date")

	// --- Валидация ---
	var formErr string
	if err != nil || amount <= 0 {
		formErr = "Сумма должна быть положительным числом"
	} else if description == "" {
		formErr = "Описание обязательно"
	} else if date == "" {
		formErr = "Дата обязательна"
	}

	// Если есть ошибка — возвращаем форму редактирования с ошибкой
	if formErr != "" {
		cats, _ := h.CatRepo.GetAll()
		
		// Создаем структуру с новыми (неверными) данными, чтобы вернуть их в поля
		// Если сумму не смогли распарсить, оставляем 0 (или старое значение)
		e := models.Expense{
			ID:          id,
			Amount:      amount, 
			Description: description,
			Date:        date,
			CategoryID:  catID,
		}

		data := map[string]interface{}{
			"Error":      formErr,
			"Expense":    e,       // Передаем то, что ввел пользователь
			"Categories": cats,
		}

		w.WriteHeader(http.StatusBadRequest)
		if err := tmpl.ExecuteTemplate(w, "layout_edit", data); err != nil {
			log.Println("template error on update validation:", err)
		}
		return
	}

	// --- Если ошибок нет: сохраняем ---
	err = h.Repo.Update(models.Expense{
		ID:          id,
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  catID,
	}, userID)
	
	if err != nil {
		log.Println("update error:", err)
		http.Error(w, "Ошибка обновления", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// Delete — удаление траты
func (h *ExpenseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(int)

	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	if err := h.Repo.Delete(id, userID); err != nil {
		log.Println("delete error:", err)
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}