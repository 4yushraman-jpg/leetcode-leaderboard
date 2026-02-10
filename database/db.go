package database

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func InitDB() {
	var err error

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:password@localhost:5432/leetcode_db?sslmode=disable"
	}

	DB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("Cannot ping database:", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS students (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		username TEXT UNIQUE NOT NULL,
		easy INTEGER DEFAULT 0,
		medium INTEGER DEFAULT 0,
		hard INTEGER DEFAULT 0,
		total INTEGER DEFAULT 0,
		rating DECIMAL DEFAULT 0.0,
		last_updated TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = DB.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
	log.Println("Connected to PostgreSQL and migrated schema!")
}
