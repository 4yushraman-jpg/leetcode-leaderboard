package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"leet-leaderboard/models"
	"net/http"
	"time"
)

type leetCodeRequest struct {
	Query     string            `json:"query"`
	Variables map[string]string `json:"variables"`
}

type leetCodeResponse struct {
	Data struct {
		MatchedUser struct {
			Username    string `json:"username"`
			SubmitStats struct {
				AcSubmissionNum []struct {
					Difficulty string `json:"difficulty"`
					Count      int    `json:"count"`
				} `json:"acSubmissionNum"`
			} `json:"submitStats"`
		} `json:"matchedUser"`

		UserContestRanking struct {
			Rating float64 `json:"rating"`
		} `json:"userContestRanking"`
	} `json:"data"`
}

func FetchStats(username string) (models.Student, error) {
	url := "https://leetcode.com/graphql"

	query := `
	query getUserProfile($username: String!) {
		matchedUser(username: $username) {
			username
			submitStats: submitStatsGlobal {
				acSubmissionNum {
					difficulty
					count
				}
			}
		}
		userContestRanking(username: $username) {
			rating
		}
	}
	`

	reqBody := leetCodeRequest{
		Query:     query,
		Variables: map[string]string{"username": username},
	}
	jsonData, _ := json.Marshal(reqBody)

	var resp *http.Response
	var err error

	for i := 0; i < 3; i++ {
		client := http.Client{Timeout: 10 * time.Second}
		resp, err = client.Post(url, "application/json", bytes.NewBuffer(jsonData))
		if err == nil && resp.StatusCode == 200 {
			break
		}
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		return models.Student{}, err
	}
	defer resp.Body.Close()

	var leetData leetCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&leetData); err != nil {
		return models.Student{}, err
	}

	if leetData.Data.MatchedUser.Username == "" {
		return models.Student{}, errors.New("user not found on LeetCode")
	}

	student := models.Student{
		Username: username,
		Rating:   leetData.Data.UserContestRanking.Rating,
	}

	for _, s := range leetData.Data.MatchedUser.SubmitStats.AcSubmissionNum {
		switch s.Difficulty {
		case "Easy":
			student.Easy = s.Count
		case "Medium":
			student.Medium = s.Count
		case "Hard":
			student.Hard = s.Count
		case "All":
			student.Total = s.Count
		}
	}

	return student, nil
}
