package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"log"
	"os/exec"
	"time"
)

func startWorker() {
	for {
		processPendingJobs()
		time.Sleep(3 * time.Second)
	}
}

func processPendingJobs() {
	// 1. Get first job with status = pending
	row := db.QueryRow(`SELECT id, command, args FROM jobs WHERE status = 'pending' ORDER BY created_at LIMIT 1`)

	var job Job
	err := row.Scan(&job.ID, &job.Command, &job.Args)
	if err == sql.ErrNoRows {
		return // no job in pending status
	} else if err != nil {
		log.Println("DB error:", err)
		return
	}

	// 2. Set the job as running
	_, err = db.Exec(`UPDATE jobs SET status = 'running', updated_at = datetime('now') WHERE id = ?`, job.ID)
	if err != nil {
		log.Println("DB update error:", err)
		return
	}

	// 3. Decode args JSON
	var args []string
	if err := json.Unmarshal([]byte(job.Args), &args); err != nil {
		log.Println("JSON decode error:", err)
		markJobFailed(job.ID, "Invalid args JSON")
		return
	}

	// 4. Run the command
	cmd := exec.Command(job.Command, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err = cmd.Run()

	exitCode := 0
	status := "done"

	if err != nil {
		status = "failed"

		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			// error before starting the command (ex: command not found)
			exitCode = -1
			stderr.WriteString(err.Error())
		}
	}

	// 5. Save result in DB
	_, err = db.Exec(`UPDATE jobs SET status=?, stdout=?, stderr=?, exit_code=?, updated_at=datetime('now') WHERE id=?`,
		status, stdout.String(), stderr.String(), exitCode, job.ID)
	if err != nil {
		log.Println("DB update error:", err)
	}
}

func markJobFailed(jobID int, msg string) {
	_, err := db.Exec(`UPDATE jobs SET status='failed', stderr=?, updated_at=datetime('now') WHERE id=?`, msg, jobID)
	if err != nil {
		log.Println("DB mark failed error:", err)
	}
}
