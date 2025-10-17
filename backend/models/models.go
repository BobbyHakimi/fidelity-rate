package models

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

type Session struct {
	ID        int    `json:"id"`
	Timestamp string `json:"timestamp"`
}
