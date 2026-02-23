package inmemory

import (
	"bytes"
	"context"
	"errors"

	"jobbersjob"
)

type DB struct {
	jobs map[int]*jobbersjob.Job
}

func New() *DB {
	return &DB{jobs: make(map[int]*jobbersjob.Job)}
}

func (i *DB) AcquireJob(ctx context.Context) (*jobbersjob.Job, error) {
	for _, v := range i.jobs {
		if v.Status == "pending" {
			return v, nil
		}
	}

	return nil, nil
}

func (d *DB) SetJobRunning(ctx context.Context, id int) error {
	job, ok := d.jobs[id]
	if !ok {
		return errors.New("job not found")
	}
	job.Status = "running"

	return nil
}

func (d *DB) SetJobSucceeded(
	ctx context.Context,
	id int,
	stdout bytes.Buffer,
	stderr bytes.Buffer,
	exitCode int,
	status string,
) error {
	if _, ok := d.jobs[id]; !ok {
		return errors.New("job not found")
	}
	stdOutPtr := stdout.String()
	stdErrPtr := stderr.String()

	job := d.jobs[id]
	job.Status = status
	job.Stdout = &stdOutPtr
	job.Stderr = &stdErrPtr
	job.ExitCode = &exitCode
	d.jobs[id] = job

	return nil
}

func (d *DB) FailJob(ctx context.Context, id int, err error) error {
	job, ok := d.jobs[id]
	if !ok {
		return errors.New("job not found")
	}
	job.Status = "failed"
	*job.Stdout = err.Error()

	return nil
}

func (d *DB) Job(ctx context.Context, id int) (*jobbersjob.Job, error) {
	job, ok := d.jobs[id]
	if !ok {
		return nil, errors.New("job not found")
	}

	return job, nil
}

func (d *DB) Jobs(ctx context.Context) ([]*jobbersjob.Job, error) {
	var jobs []*jobbersjob.Job
	for _, v := range d.jobs {
		jobs = append(jobs, v)
	}
	return jobs, nil
}

func (d *DB) AddJob(ctx context.Context, cmd string, args string) (int, error) {
	id := len(d.jobs) + 1
	job := &jobbersjob.Job{
		Command: cmd,
		Args:    args,
		ID:      id,
		Status:  "pending",
	}
	d.jobs[id] = job

	return id, nil
}
