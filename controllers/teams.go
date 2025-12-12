package controllers

import (
	"encoding/json"
	"f1-api/models"
	"net/http"
)

var Teams []models.Team

func GetTeams(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Teams)
}

func AddTeam(w http.ResponseWriter, r *http.Request) {
	var t models.Team

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	Teams = append(Teams, t)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}
