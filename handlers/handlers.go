package handlers

import (
	"encoding/json"
	"leet-leaderboard/client"
	"leet-leaderboard/database"
	"leet-leaderboard/models"
	"net/http"
	"time"
)

type CreateStudentRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

func CreateStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateStudentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Username == "" {
		http.Error(w, "Name and Username are required", http.StatusBadRequest)
		return
	}

	var exists int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM students WHERE username = $1", req.Username).Scan(&exists)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if exists > 0 {
		http.Error(w, "Student already exists", http.StatusConflict)
		return
	}

	stats, err := client.FetchStats(req.Username)
	if err != nil {
		http.Error(w, "Invalid LeetCode username or API error: "+err.Error(), http.StatusBadRequest)
		return
	}

	query := `
	INSERT INTO students (name, username, easy, medium, hard, total, rating, last_updated)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err = database.DB.Exec(query, req.Name, req.Username, stats.Easy, stats.Medium, stats.Hard, stats.Total, stats.Rating, time.Now())
	if err != nil {
		http.Error(w, "Failed to save student", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Student added successfully!"})
}

func GetLeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, name, username, easy, medium, hard, total, rating, last_updated FROM students ORDER BY rating DESC`

	rows, err := database.DB.Query(query)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var leaderboard []models.Student
	for rows.Next() {
		var s models.Student
		err := rows.Scan(&s.ID, &s.Name, &s.Username, &s.Easy, &s.Medium, &s.Hard, &s.Total, &s.Rating, &s.LastUpdated)
		if err != nil {
			http.Error(w, "Error scanning rows", http.StatusInternalServerError)
			return
		}
		leaderboard = append(leaderboard, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(leaderboard)
}

type UpdateStudentRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

func DeleteStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Only DELETE allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM students WHERE id = $1`
	result, err := database.DB.Exec(query, id)
	if err != nil {
		http.Error(w, "Failed to delete student", http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func UpdateStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Only PUT allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.PathValue("id")
	var req UpdateStudentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var oldUsername string
	err := database.DB.QueryRow("SELECT username FROM students WHERE id = $1", id).Scan(&oldUsername)
	if err != nil {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	if req.Username != "" && req.Username != oldUsername {
		stats, err := client.FetchStats(req.Username)
		if err != nil {
			http.Error(w, "New username is invalid on LeetCode", http.StatusBadRequest)
			return
		}

		query := `
		UPDATE students 
		SET name=$1, username=$2, easy=$3, medium=$4, hard=$5, total=$6, rating=$7, last_updated=$8
		WHERE id=$9`

		_, err = database.DB.Exec(query, req.Name, req.Username, stats.Easy, stats.Medium, stats.Hard, stats.Total, stats.Rating, time.Now(), id)
		if err != nil {
			http.Error(w, "Database Update Error", http.StatusInternalServerError)
			return
		}

	} else {
		query := `UPDATE students SET name=$1 WHERE id=$2`
		_, err = database.DB.Exec(query, req.Name, id)
		if err != nil {
			http.Error(w, "Database Update Error", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Student updated successfully"})
}
