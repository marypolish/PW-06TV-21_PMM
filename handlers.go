package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// Отримання списку пристроїв
func getDevicesHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /api/devices")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

// Додавання нового пристрою
func addDeviceHandler(w http.ResponseWriter, r *http.Request) {
	var dev Device
	if err := json.NewDecoder(r.Body).Decode(&dev); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	mu.Lock()
	dev.ID = nextID
	nextID++
	devices = append(devices, dev)
	mu.Unlock()

	log.Printf("Added device: %s (%s)", dev.Name, dev.Type)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dev)
}
