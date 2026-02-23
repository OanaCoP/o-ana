package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"jobbersjob"
)

type CreateJobRequest struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func jobsHandler(store jobbersjob.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			log.Println("Method is POST")
			createJobHandler(w, r, store)
		case http.MethodGet:
			path := r.URL.Path
			log.Println("Path is:", path)
			if path == "/jobs" {
				log.Println("Method is GET all")
				getJobsHandler(w, r, store)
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
				getJobByIDHandler(w, r, id, store)
				return
			}
			log.Println("What happened???")
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func createJobHandler(w http.ResponseWriter, r *http.Request, store jobbersjob.Store) {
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

	id, err := store.AddJob(r.Context(), req.Command, string(argsJSON))
	if err != nil {
		http.Error(w, "Failed to add job", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":     id,
		"status": "pending",
	})
}

func getJobsHandler(w http.ResponseWriter, r *http.Request, store jobbersjob.Store) {
	jobs, err := store.Jobs(r.Context())
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

func getJobByIDHandler(w http.ResponseWriter, r *http.Request, id int, store jobbersjob.Store) {
	// URL: /jobs/123
	job, err := store.Job(r.Context(), id)
	if err != nil {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}
