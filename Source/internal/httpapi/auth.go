package httpapi

import (
	"net/http"

	"geometryfigure/internal/service"
)

func (router *Router) handleAuth(w http.ResponseWriter, r *http.Request, path string) {
	switch path {
	case "/api/auth/login":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
			return
		}
		var payload service.LoginPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		response, err := router.auth.Login(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, response)
	case "/api/auth/register":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
			return
		}
		var payload service.RegisterPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		response, err := router.auth.Register(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, response)
	case "/api/auth/me":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
			return
		}
		user, err := router.auth.Me(authToken(r))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, user)
	case "/api/auth/logout":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
			return
		}
		router.auth.Logout(authToken(r))
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Маршрут не найден."})
	}
}
