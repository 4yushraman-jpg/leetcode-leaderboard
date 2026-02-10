package models

import "time"

type Student struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Username    string    `json:"username"`
	Easy        int       `json:"easy"`
	Medium      int       `json:"medium"`
	Hard        int       `json:"hard"`
	Total       int       `json:"total"`
	Rating      float64   `json:"rating"`
	LastUpdated time.Time `json:"last_updated"`
}
