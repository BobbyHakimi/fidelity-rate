package handlers

import (
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/robert-hakimi/fidelity-rate/backend/db"
	"github.com/robert-hakimi/fidelity-rate/backend/models"
)

// Helper: contains
func contains(arr []string, s string) bool {
	for _, v := range arr {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}

// UsersHandler handles GET and POST for /users
func UsersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.DB.Query("SELECT id, name, score FROM users")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		users := []models.User{}
		for rows.Next() {
			var u models.User
			rows.Scan(&u.ID, &u.Name, &u.Score)
			users = append(users, u)
		}
		json.NewEncoder(w).Encode(users)

	case http.MethodPost:
		var u models.User
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &u)

		_, err := db.DB.Exec("INSERT INTO users(name, score) VALUES (?, ?)", u.Name, 0)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(u)

	default:
		http.Error(w, "Method not allowed", 405)
	}
}

// SessionHandler handles POST for /session
func SessionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}

	var payload struct {
		Present []string `json:"present"`
	}
	body, _ := ioutil.ReadAll(r.Body)
	json.Unmarshal(body, &payload)

	// Create a new session
	res, err := db.DB.Exec("INSERT INTO sessions DEFAULT VALUES")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	sessionID, _ := res.LastInsertId()

	// Get all users
	rows, _ := db.DB.Query("SELECT id, name, score FROM users")
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Name, &u.Score)
		users = append(users, u)
	}

	// Update scores and attendance
	for _, u := range users {
		present := contains(payload.Present, u.Name)
		if present {
			u.Score += 1
		} else {
			u.Score -= 1
		}
		db.DB.Exec("UPDATE users SET score = ? WHERE id = ?", u.Score, u.ID)
		db.DB.Exec("INSERT INTO attendance(session_id, user_id, present) VALUES (?, ?, ?)", sessionID, u.ID, present)
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(users)
}
