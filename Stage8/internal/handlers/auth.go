package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"log"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"Stage8/internal/repository"
)

type AuthHandler struct {
	Users *repository.UserRepository
	DB    *sql.DB
}

// Register — регистрация нового пользователя
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if err := tmpl.ExecuteTemplate(w, "layout_register", nil); err != nil {
			log.Println("template error:", err)
			http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		}
		return
	}

	r.ParseForm()
	email := r.FormValue("email")
	password := r.FormValue("password")

	// Хэшируем пароль через bcrypt
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("bcrypt error:", err)
		http.Error(w, "Ошибка хэширования", http.StatusInternalServerError)
		return
	}

	err = h.Users.Create(email, string(hash))
	if err != nil {
		// Пользователь уже существует (или другая ошибка БД)
		data := map[string]interface{}{
			"Error": "Пользователь с таким email уже существует или введены неверные данные",
			"Email": email,
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := tmpl.ExecuteTemplate(w, "layout_register", data); err != nil {
			log.Println("template error on register validation:", err)
		}
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Login — вход пользователя
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if err := tmpl.ExecuteTemplate(w, "layout_login", nil); err != nil {
			log.Println("template error:", err)
			http.Error(w, "Ошибка шаблона", http.StatusInternalServerError)
		}
		return
	}

	r.ParseForm()
	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := h.Users.GetByEmail(email)
	if err != nil {
		// Неверный email
		data := map[string]interface{}{
			"Error": "Неверный email или пароль",
			"Email": email,
		}
		w.WriteHeader(http.StatusUnauthorized)
		tmpl.ExecuteTemplate(w, "layout_login", data)
		return
	}

	// Сравниваем введённый пароль с хэшем
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		// Неверный пароль
		data := map[string]interface{}{
			"Error": "Неверный email или пароль",
			"Email": email,
		}
		w.WriteHeader(http.StatusUnauthorized)
		tmpl.ExecuteTemplate(w, "layout_login", data)
		return
	}

	// Генерируем случайный session_id
	b := make([]byte, 32)
	rand.Read(b)
	sessionID := hex.EncodeToString(b)

	// Сохраняем сессию в БД
	_, err = h.DB.Exec(
		"INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, user.ID, time.Now().Add(24*time.Hour),
	)
	if err != nil {
		log.Println("session error:", err)
		http.Error(w, "Ошибка сессии", http.StatusInternalServerError)
		return
	}

	// Ставим cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// Logout — выход
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.DB.Exec("DELETE FROM sessions WHERE session_id = ?", cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}