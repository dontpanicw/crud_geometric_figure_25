package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"geometryfigure/internal/service"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Auth-Token")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.WriteHeader(status)
	if status != http.StatusNoContent {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, err error) {
	var httpErr service.HTTPError
	if errors.As(err, &httpErr) {
		writeJSON(w, httpErr.Status, map[string]string{"error": httpErr.Message})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка сервера."})
}

func decodeJSON(r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return service.HTTPError{Status: http.StatusBadRequest, Message: "Тело запроса должно быть корректным JSON."}
	}
	return nil
}

func idFromPath(path, prefix string) (int, bool) {
	suffix := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	if suffix == "" {
		return 0, false
	}
	id, err := strconv.Atoi(strings.Split(suffix, "/")[0])
	return id, err == nil && id > 0
}

func authToken(r *http.Request) string {
	return strings.TrimSpace(r.Header.Get("X-Auth-Token"))
}

func (router *Router) requireRole(r *http.Request, allowed ...string) error {
	token := authToken(r)
	if token == "" {
		return service.HTTPError{Status: http.StatusUnauthorized, Message: "Требуется авторизация."}
	}
	user, err := router.auth.Me(token)
	if err != nil {
		return err
	}
	current := strings.ToLower(user.Role)
	for _, item := range allowed {
		if current == item {
			return nil
		}
	}
	return service.HTTPError{Status: http.StatusForbidden, Message: "Недостаточно прав для выполнения операции."}
}
