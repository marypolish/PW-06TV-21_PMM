package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Middleware для логування запитів
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.RequestURI, time.Since(start))
	})
}

func main() {
	r := mux.NewRouter()

	// API маршрути
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/devices", getDevicesHandler).Methods("GET")
	api.HandleFunc("/devices", addDeviceHandler).Methods("POST")

	// Обслуговування статичних файлів (UI)
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	// Використання Middleware
	r.Use(loggingMiddleware)

	srv := &http.Server{
		Handler:      r,
		Addr:         "127.0.0.1:8081",
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println("Microgrid Portal started at http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
