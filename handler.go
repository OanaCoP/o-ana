package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type CreateJobRequest struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

type Job struct {
	ID        int     `json:"id"`
	Command   string  `json:"command"`
	Args      string  `json:"args"` // JSON string
	Status    string  `json:"status"`
	ExitCode  *int    `json:"exit_code"`
	Stdout    *string `json:"stdout"`
	Stderr    *string `json:"stderr"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

func jobsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		log.Println("Method is POST")
		createJobHandler(w, r)
	case http.MethodGet:
		path := r.URL.Path
		log.Println("Path is:", path)
		if path == "/jobs" {
			log.Println("Method is GET all")
			getJobsHandler(w, r)
			return
		}
		if strings.HasPrefix(path, "/jobs/") {
			log.Println("Method is GET with id")
			idStr := strings.TrimPrefix(r.URL.Path, "/jobs/")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.Error(w, "Invalid job ID", http.StatusBadRequest)
				return
			}
			getJobByIDHandler(w, r, id)
			return
		}
		log.Println("What happened???")
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createJobHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateJobRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Command == "" {
		http.Error(w, "Command is required", http.StatusBadRequest)
		return
	}

	argsJSON, err := json.Marshal(req.Args)
	if err != nil {
		http.Error(w, "Failed to process args", http.StatusInternalServerError)
		return
	}

	result, err := db.Exec(
		`INSERT INTO jobs (command, args, status, created_at, updated_at) 
		VALUES (?, ?, ?, datetime('now'), datetime('now'))`,
		req.Command,
		string(argsJSON),
		"pending",
	)
	if err != nil {
		fmt.Println("DB Exec error:", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "pending",
	})
}

func getJobsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT id, command, args, status, exit_code, stdout, stderr, created_at, updated_at FROM jobs`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var jobs []Job

	for rows.Next() {
		var job Job
		err := rows.Scan(&job.ID, &job.Command, &job.Args, &job.Status, &job.ExitCode,
			&job.Stdout, &job.Stderr, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		jobs = append(jobs, job)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

func getJobByIDHandler(w http.ResponseWriter, r *http.Request, id int) {
	// URL: /jobs/123
	row := db.QueryRow(`SELECT id, command, args, status, exit_code, stdout, stderr, created_at, updated_at FROM jobs WHERE id = ?`, id)

	var job Job
	err := row.Scan(&job.ID, &job.Command, &job.Args, &job.Status, &job.ExitCode,
		&job.Stdout, &job.Stderr, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}
