package main

import (
	UserServise "big_project/internal/service"
	APIHelper "big_project/pkg/utils"
	"fmt"
	"log"
	"net/http"
	"strings"
)

func apiRouter(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	log.Printf("%s %s", r.Method, r.URL.Path)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch {
	case r.URL.Path == "/api/auth":
		if r.Method == "POST" {
			UserServise.Authenticate(w, r)
		}
	case r.URL.Path == "/api/users":
		if r.Method == "GET" {
			UserServise.GetUsersHandler(w, r)
		} else if r.Method == "POST" {
			UserServise.CreateUserHandler(w, r)
		} else {
			APIHelper.SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	case strings.HasPrefix(r.URL.Path, "/api/users/"):
		if r.Method == "GET" {
			UserServise.GetUserHandler(w, r)
		} else {
			APIHelper.SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	default:
		APIHelper.SendError(w, http.StatusNotFound, "Endpoint not found")
	}
}
func main() {
	http.HandleFunc("/api/", apiRouter)
	fmt.Println("API сервер запущен на http://localhost:8080")
	// Запускаем сервер
	log.Fatal(http.ListenAndServe(":8080", nil))
}
