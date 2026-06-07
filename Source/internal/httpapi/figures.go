package httpapi

import (
	"net/http"

	"geometryfigure/internal/service"
)

func (router *Router) handleFigures(w http.ResponseWriter, r *http.Request) {
	id, hasID := idFromPath(r.URL.Path, "/api/figures")

	switch r.Method {
	case http.MethodGet:
		if hasID {
			figure, err := router.figures.Get(id)
			if err != nil {
				writeError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, figure)
			return
		}
		figures, err := router.figures.List()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, figures)
	case http.MethodPost:
		if err := router.requireRole(r, "admin", "editor"); err != nil {
			writeError(w, err)
			return
		}
		var payload service.FigurePayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		figure, err := router.figures.Create(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, figure)
	case http.MethodPut:
		if !hasID {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Фигура не найдена."})
			return
		}
		if err := router.requireRole(r, "admin", "editor"); err != nil {
			writeError(w, err)
			return
		}
		var payload service.FigurePayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		figure, err := router.figures.Update(id, payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, figure)
	case http.MethodDelete:
		if !hasID {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Фигура не найдена."})
			return
		}
		if err := router.requireRole(r, "admin", "editor"); err != nil {
			writeError(w, err)
			return
		}
		if err := router.figures.Delete(id); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
	}
}

func (router *Router) handleCalculations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, router.figures.ListCalculations())
	case http.MethodPost:
		if err := router.requireRole(r, "admin", "editor"); err != nil {
			writeError(w, err)
			return
		}
		var payload service.CalculationPayload
		if err := decodeJSON(r, &payload); err != nil {
			writeError(w, err)
			return
		}
		calculation, err := router.figures.CreateCalculation(payload)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, calculation)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Метод не поддерживается."})
	}
}

func (router *Router) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := router.figures.Stats()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}
