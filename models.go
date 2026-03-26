package main

import "sync"

type Device struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Type   string  `json:"type"`   // Solar, Wind, Battery
	Power  float64 `json:"power"`  // Поточна генерація (кВт)
	Status string  `json:"status"` // Online, Offline
}

// Імітація бази даних у пам'яті з м'ютексом для безпеки
var (
	devices = []Device{
		{ID: 1, Name: "Solar Panel A1", Type: "Solar", Power: 5.2, Status: "Online"},
	}
	nextID = 2
	mu     sync.Mutex
)
