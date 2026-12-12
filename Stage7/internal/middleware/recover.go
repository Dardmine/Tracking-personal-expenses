package middleware

import (
	"log"
	"net/http"
)

// Recover ловит панику в обработчике и превращает её в ответ 500.
func Recover(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Паника: %v", err)
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				// Простая HTML-страница без шаблона — никаких зависимостей от handlers
				w.Write([]byte(`<!DOCTYPE html>
<html lang="ru"><head><meta charset="UTF-8"><title>500</title></head>
<body><h2>500 — Внутренняя ошибка сервера</h2>
<p>Что-то пошло не так. <a href="/expenses">На главную</a></p></body></html>`))
			}
		}()
		next(w, r)
	}
}