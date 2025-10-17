package db

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./fidelity.db")
	if err != nil {
		log.Fatal(err)
	}

	createUsers := `
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT UNIQUE NOT NULL,
        score INTEGER DEFAULT 0
    );`
	_, err = DB.Exec(createUsers)
	if err != nil {
		log.Fatal(err)
	}

	createSessions := `
    CREATE TABLE IF NOT EXISTS sessions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
    );`
	_, err = DB.Exec(createSessions)
	if err != nil {
		log.Fatal(err)
	}

	createAttendance := `
    CREATE TABLE IF NOT EXISTS attendance (
        session_id INTEGER,
        user_id INTEGER,
        present BOOLEAN,
        FOREIGN KEY(session_id) REFERENCES sessions(id),
        FOREIGN KEY(user_id) REFERENCES users(id)
    );`
	_, err = DB.Exec(createAttendance)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database initialized successfully")
}
