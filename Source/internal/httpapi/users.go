package httpapi

import (
	"net/http"

	"geometryfigure/internal/service"
)

func (router *Router) handleUsers(w http.ResponseWriter, r *http.Request, prefix string) {
	id, hasID := idFromPath(r.URL.Path, prefix)

	switch r.Method {
	case http.MethodGet:
		if hasID {
			user, err := router.users.Get(id)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, user)
			return
		}
		writeJSON(w, http.StatusOK, router.users.List())
	case http.MethodPost:
		var payload service.UserPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		user, err := router.users.Create(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, user)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
	}
}
