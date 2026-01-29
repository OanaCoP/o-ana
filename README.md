# Homework: Job Queue with Command Execution

## Goal
Build an HTTP server that queues and executes system commands. Submit a command via API, a worker executes it, and you can check the results.

## Requirements

### Database Schema
Create a `jobs` table:
- `id` (UUID, primary key)
- `command` (text) - e.g., "echo"
- `args` (text array) - e.g., ["hello", "world"]
- `status` (text) - "pending", "running", "completed", or "failed"
- `exit_code` (integer, nullable)
- `stdout` (text, nullable)
- `stderr` (text, nullable)
- `created_at`, `updated_at` (timestamps)

Add index: `CREATE INDEX idx_jobs_status ON jobs(status) WHERE status = 'pending';`

### API Endpoints

**POST /jobs** - Create a job
```json
{
  "command": "sleep",
  "args": ["3"]
}
```
Returns: `201 Created` with job ID

**GET /jobs/:id** - Get job details with output

**GET /jobs** - List all jobs

### Worker
Background goroutine that:
1. Polls database every 2-3 seconds
2. Claims one pending job: `SELECT ... FOR UPDATE SKIP LOCKED LIMIT 1`
3. Sets status to "running"
4. Executes command with `os/exec`
5. Captures stdout/stderr and exit code
6. Updates to "completed" (exit 0) or "failed" (non-zero)

### Command Execution
```go
cmd := exec.Command(job.Command, job.Args...)
var stdout, stderr bytes.Buffer
cmd.Stdout = &stdout
cmd.Stderr = &stderr
err := cmd.Run()
// Handle exit code from err
```

## Test Commands
- `["echo", "hello"]`
- `["sleep", "2"]`
- `["ls", "-la"]`
- `["ls", "/nonexistent"]` (should fail gracefully)

## Success Criteria
- Submit jobs via API
- Worker executes them automatically
- Results are stored and retrievable
- Failed commands don't crash the system

## Deliverables
- Git repo with code
- README with setup instructions and example curl commands

**Time estimate:** 3-4 hours
