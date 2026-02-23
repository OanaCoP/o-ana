package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"

	"jobbersjob"
)

type DB struct {
	db *sql.DB
}

func New() (*DB, error) {
	db, err := sql.Open("sqlite", "./jobs.db")
	if err != nil {
		return nil, fmt.Errorf("error opening db: %v", err)
	}

	err = db.Ping()
	if err != nil {
		return nil, fmt.Errorf("error pinging db: %v", err)
	}

	return &DB{db: db}, nil
}

func (d *DB) AcquireJob(ctx context.Context) (*jobbersjob.Job, error) {
	row := d.db.QueryRow(`
		SELECT id, command, args 
			FROM jobs 
			WHERE status = 'pending' 
			ORDER BY created_at 
			LIMIT 1`)

	var job jobbersjob.Job
	err := row.Scan(&job.ID, &job.Command, &job.Args)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	return &job, nil
}

func (d *DB) SetJobRunning(ctx context.Context, id int) error {
	_, err := d.db.Exec(`
		UPDATE jobs SET status = 'running', updated_at = datetime('now') 
			WHERE id = ?`, id)
	if err != nil {
		return err
	}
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
	_, err := d.db.Exec(`
		UPDATE jobs 
			SET status=?, stdout=?, stderr=?, exit_code=?, updated_at=datetime('now') 
			WHERE id=?`,
		status, stdout.String(), stderr.String(), exitCode, id)
	if err != nil {
		return fmt.Errorf("error updating job: %v", err)
	}

	return nil
}

func (d *DB) FailJob(ctx context.Context, id int, err error) error {
	_, dbErr := d.db.Exec(`
		UPDATE jobs 
			SET status='failed', stderr=?, updated_at=datetime('now') 
			WHERE id=?`, err.Error(), id)
	if dbErr != nil {
		return fmt.Errorf("error setting failed status job: %v", err)
	}

	return nil
}

func (d *DB) Job(ctx context.Context, id int) (*jobbersjob.Job, error) {
	row := d.db.QueryRow(`
		SELECT 
		    id, command, args, status, exit_code, stdout, stderr, created_at, updated_at 
		FROM jobs 
		WHERE id = ?`, id)

	var job jobbersjob.Job
	err := row.Scan(&job.ID, &job.Command, &job.Args, &job.Status, &job.ExitCode,
		&job.Stdout, &job.Stderr, &job.CreatedAt, &job.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("error getting job: %v", err)
	}

	return &job, nil
}

func (d *DB) Jobs(ctx context.Context) ([]*jobbersjob.Job, error) {
	rows, err := d.db.Query(`
		SELECT 
		    id, command, args, status, exit_code, stdout, stderr, created_at, updated_at 
		FROM jobs`)
	if err != nil {
		return nil, fmt.Errorf("error getting jobs: %v", err)
	}
	defer rows.Close()

	var jobs []*jobbersjob.Job
	for rows.Next() {
		job := &jobbersjob.Job{}
		err = rows.Scan(&job.ID, &job.Command, &job.Args, &job.Status, &job.ExitCode,
			&job.Stdout, &job.Stderr, &job.CreatedAt, &job.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("error getting jobs: %v", err)
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func (d *DB) AddJob(ctx context.Context, cmd string, args string) (int, error) {
	result, err := d.db.Exec(
		`INSERT INTO jobs 
    		(command, args, status, created_at, updated_at) 
		VALUES 
		(?, ?, ?, datetime('now'), datetime('now'))`,
		cmd, args, "pending")
	if err != nil {
		return 0, fmt.Errorf("error adding job: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error adding job: %v", err)
	}

	return int(id), nil
}
