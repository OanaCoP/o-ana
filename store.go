package jobbersjob

import (
	"bytes"
	"context"
)

type Store interface {
	AcquireJob(ctx context.Context) (*Job, error)
	SetJobRunning(ctx context.Context, id int) error
	SetJobSucceeded(ctx context.Context, id int, stdout, stderr bytes.Buffer, exitCode int, status string) error
	FailJob(ctx context.Context, id int, err error) error
	Job(ctx context.Context, id int) (*Job, error)
	Jobs(context.Context) ([]*Job, error)
	AddJob(ctx context.Context, cmd string, args string) (int, error)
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
