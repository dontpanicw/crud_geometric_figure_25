package httpapi

import (
	"log"
	"net/http"
	"strings"

	"geometryfigure/internal/service"
)

type Router struct {
	auth       *service.AuthService
	users      *service.UserService
	categories *service.CategoryService
	figures    *service.FigureService
	static     http.Handler
}

func NewRouter(auth *service.AuthService, users *service.UserService, categories *service.CategoryService, figures *service.FigureService, publicDir string) *Router {
	return &Router{
		auth:       auth,
		users:      users,
		categories: categories,
		figures:    figures,
		static:     http.FileServer(http.Dir(publicDir)),
	}
}

func (router *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimRight(r.URL.Path, "/")
	if path == "" {
		path = "/"
	}
	log.Printf("%s %s", r.Method, path)

	if r.Method == http.MethodOptions {
		writeJSON(w, http.StatusNoContent, nil)
		return
	}

	switch {
	case path == "/health":
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": "geometry-figure"})
	case path == "/api/auth/login" || path == "/api/auth/register" || path == "/api/auth/logout" || path == "/api/auth/me":
		router.handleAuth(w, r, path)
	case path == "/users" || strings.HasPrefix(path, "/users/"):
		router.handleUsers(w, r, "/users")
	case path == "/api/users" || strings.HasPrefix(path, "/api/users/"):
		router.handleUsers(w, r, "/api/users")
	case path == "/api/categories" || strings.HasPrefix(path, "/api/categories/"):
		router.handleCategories(w, r)
	case path == "/api/figures" || strings.HasPrefix(path, "/api/figures/"):
		router.handleFigures(w, r)
	case path == "/api/calculations":
		router.handleCalculations(w, r)
	case path == "/api/stats":
		router.handleStats(w, r)
	default:
		router.static.ServeHTTP(w, r)
	}
}
