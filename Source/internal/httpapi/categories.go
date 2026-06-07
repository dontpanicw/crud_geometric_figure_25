package httpapi

import (
	"net/http"

	"geometryfigure/internal/service"
)

func (router *Router) handleCategories(w http.ResponseWriter, r *http.Request) {
	id, hasID := idFromPath(r.URL.Path, "/api/categories")

	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, router.categories.List())
	case http.MethodPost:
		if err := router.requireRole(r, "admin"); err != nil {
			writeError(w, err)
			return
		}
		var payload service.CategoryPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		category, err := router.categories.Create(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, category)
	case http.MethodPut:
		if !hasID {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Категория не найдена."})
			return
		}
		if err := router.requireRole(r, "admin"); err != nil {
			writeError(w, err)
			return
		}
		var payload service.CategoryPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		category, err := router.categories.Update(id, payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, category)
	case http.MethodDelete:
		if !hasID {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Категория не найдена."})
			return
		}
		if err := router.requireRole(r, "admin"); err != nil {
			writeError(w, err)
			return
		}
		if err := router.categories.Delete(id); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
	}
}
