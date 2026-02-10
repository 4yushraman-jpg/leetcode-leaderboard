package main

import (
	"fmt"
	"leet-leaderboard/client"
	"leet-leaderboard/database"
	"leet-leaderboard/handlers"
	"leet-leaderboard/middleware"
	"log"
	"net/http"
	"time"
)

func main() {
	database.InitDB()

	http.HandleFunc("GET /admin/verify", middleware.BasicAuth(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	http.HandleFunc("GET /leaderboard", handlers.GetLeaderboardHandler)

	http.HandleFunc("POST /students", middleware.BasicAuth(handlers.CreateStudentHandler))
	http.HandleFunc("PUT /students/{id}", middleware.BasicAuth(handlers.UpdateStudentHandler))
	http.HandleFunc("DELETE /students/{id}", middleware.BasicAuth(handlers.DeleteStudentHandler))

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	go startBackgroundWorker()

	fmt.Println("LeetCode Leaderboard running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func startBackgroundWorker() {
	updateAllStudents()

	for {
		now := time.Now()

		nextRun := time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, now.Location())

		if nextRun.Before(now) {
			nextRun = nextRun.Add(24 * time.Hour)
		}

		sleepDuration := nextRun.Sub(now)
		fmt.Printf("Worker: Next update scheduled for %s (sleeping for %v)\n", nextRun.Format("2006-01-02 15:04:05"), sleepDuration)

		time.Sleep(sleepDuration)

		fmt.Println("Worker: Starting scheduled daily update...")
		updateAllStudents()
	}
}

func updateAllStudents() {
	rows, err := database.DB.Query("SELECT username FROM students")
	if err != nil {
		log.Println("Worker Error: Failed to fetch students:", err)
		return
	}
	defer rows.Close()

	var usernames []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err == nil {
			usernames = append(usernames, u)
		}
	}

	fmt.Printf("Worker: Found %d students to update.\n", len(usernames))

	for _, user := range usernames {
		newStats, err := client.FetchStats(user)
		if err != nil {
			log.Printf("Failed to update %s: %v\n", user, err)
			continue
		}

		_, err = database.DB.Exec(`
		UPDATE students 
    	SET easy=$1, medium=$2, hard=$3, total=$4, rating=$5, last_updated=$6 
    	WHERE username=$7`,
			newStats.Easy, newStats.Medium, newStats.Hard, newStats.Total, newStats.Rating, time.Now(), user,
		)

		if err != nil {
			log.Printf("DB Error updating %s: %v\n", user, err)
		} else {
			fmt.Printf("Updated %s (Total: %d)\n", user, newStats.Total)
		}

		time.Sleep(2 * time.Second)
	}
	fmt.Println("Worker: Update cycle complete.")
}
