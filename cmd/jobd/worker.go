package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os/exec"
	"time"

	"jobbersjob"
)

func StartWorker(store jobbersjob.Store) {
	for {
		processPendingJobs(store)
		time.Sleep(3 * time.Second)
	}
}

func processPendingJobs(store jobbersjob.Store) {
	ctx := context.Background()
	job, err := store.AcquireJob(ctx)
	if err != nil {
		log.Println(err)
	}

	if job == nil {
		return
	}

	// 2. Set the job as running
	if err = store.SetJobRunning(ctx, job.ID); err != nil {
		log.Println(err)
	}

	// 3. Decode args JSON
	var args []string
	if err = json.Unmarshal([]byte(job.Args), &args); err != nil {
		if err = store.FailJob(ctx, job.ID, err); err != nil {
			log.Println(err)
		}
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

	// 5. Save result in Store
	err = store.SetJobSucceeded(ctx, job.ID, stdout, stderr, exitCode, status)
	if err != nil {
		log.Println("Store update error:", err)
	}
}
