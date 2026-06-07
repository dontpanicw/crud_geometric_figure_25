package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"geometryfigure/internal/httpapi"
	"geometryfigure/internal/service"
	"geometryfigure/internal/store"
)

func main() {
	host := env("HOST", "127.0.0.1")
	port := env("PORT", "3000")

	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	publicDir := filepath.Join(root, "public")

	appStore := store.New()
	users := service.NewUserService(appStore)
	auth := service.NewAuthService(appStore, users)
	categories := service.NewCategoryService(appStore)
	figures := service.NewFigureService(appStore)
	router := httpapi.NewRouter(auth, users, categories, figures, publicDir)

	addr := host + ":" + port
	log.Printf("Geometry Figure app is running: http://%s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
