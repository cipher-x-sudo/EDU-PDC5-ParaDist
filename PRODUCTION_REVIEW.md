# Production Readiness Review - Distributed Hash Cracker (DHC)

**Review Date:** $(date)  
**Reviewer:** Senior Software Engineer  
**Status:** Pre-Production Assessment

---

## Executive Summary

This codebase is a well-structured distributed hash cracking system with a Go backend (master/worker), PostgreSQL database, and Svelte frontend. However, **several critical issues must be addressed before production deployment**, including database schema mismatches, incomplete task completion logic, and missing infrastructure components.

---

## 1. CRITICAL ISSUES (Must-Fix Before Deployment)

### 1.1 Database Schema Status Mismatch
**Severity:** CRITICAL  
**Location:** `db/schema.sql` vs `master/storage/chunks.go`, `master/scheduler/chunk_generator.go`

**Issue:**
- Schema defines chunk status enum: `'pending', 'assigned', 'done', 'failed'`
- Code uses: `'queued'` (in chunk_generator.go) and `'completed'` (in chunks.go)
- Code queries for `status='queued'` but schema only has `'pending'`
- Code updates to `status='completed'` but schema only has `'done'`

**Impact:** 
- Chunk assignment will fail (no chunks match `status='queued'`)
- Chunk completion updates will fail (invalid enum value `'completed'`)
- System will be non-functional

**Fix:**
```sql
-- Option 1: Update schema to match code
ALTER TYPE chunk_status RENAME VALUE 'pending' TO 'queued';
ALTER TYPE chunk_status RENAME VALUE 'done' TO 'completed';

-- OR Option 2: Update code to match schema (recommended for consistency)
-- Change all 'queued' to 'pending' and 'completed' to 'done'
```

**Files to Update:**
- `master/scheduler/chunk_generator.go` (lines 77, 148): Change `"queued"` → `"pending"`
- `master/storage/chunks.go` (lines 30, 88, 133): Change `'queued'` → `'pending'`, `'completed'` → `'done'`
- `master/storage/chunks.go` (line 91): Change `'completed'` → `'done'`

---

### 1.2 Results Table Column Mismatch
**Severity:** CRITICAL  
**Location:** `db/schema.sql` vs `master/storage/results.go`

**Issue:**
- Schema defines `results.cracked_at TIMESTAMP`
- Code tries to update `finished_at` (which doesn't exist)

**Impact:**
- Result submission will fail with SQL error
- No results can be saved to database

**Fix:**
```go
// master/storage/results.go line 24
// Change:
DO UPDATE SET plaintext=$2, found=$3, finished_at=now()
// To:
DO UPDATE SET plaintext=$2, found=$3, cracked_at=now()
```

---

### 1.3 Missing Task Completion Logic
**Severity:** CRITICAL  
**Location:** `master/grpc/handlers.go`

**Issue:**
- Tasks are only marked `'completed'` when hash is found (line 119-122)
- When all chunks finish without finding a match, task remains in `'running'` status forever
- No background job or trigger to check if all chunks are done

**Impact:**
- Tasks never complete if hash isn't found
- Frontend will show tasks as perpetually "running"
- Database accumulates incomplete tasks

**Fix:**
Add logic to check if all chunks are complete after each chunk completion:

```go
// In master/grpc/handlers.go SubmitResult function, after MarkChunkComplete:

// Check if all chunks for this task are complete
allComplete, err := s.Store.CheckAllChunksComplete(req.TaskId)
if err != nil {
    return &pb.ResultResponse{Ok: false}, err
}

if allComplete {
    // Mark task as completed even if hash wasn't found
    if err := s.Store.MarkTaskComplete(req.TaskId); err != nil {
        return &pb.ResultResponse{Ok: false}, err
    }
}
```

Add new storage method:
```go
// master/storage/chunks.go
func (s *Store) CheckAllChunksComplete(taskID string) (bool, error) {
    var total, completed int
    err := s.DB.QueryRow(`
        SELECT 
            COUNT(*) as total,
            COUNT(*) FILTER (WHERE status = 'done') as completed
        FROM chunks
        WHERE task_id = $1
    `, taskID).Scan(&total, &completed)
    if err != nil {
        return false, err
    }
    return total > 0 && total == completed, nil
}
```

---

### 1.4 Wordlist File Access Missing
**Severity:** CRITICAL  
**Location:** `docker/docker-compose.yml`, `worker/engine/wordlist.go`

**Issue:**
- Workers need access to wordlist files at paths like `deploy/wordlists/test.txt`
- Docker containers don't have wordlist files mounted
- Workers will fail to open wordlist files

**Impact:**
- All wordlist-based tasks will fail immediately
- Workers cannot process wordlist chunks

**Fix:**
Add volume mount to docker-compose.yml:
```yaml
worker:
  # ... existing config ...
  volumes:
    - ../deploy/wordlists:/app/wordlists:ro
```

Update wordlist path handling to use absolute paths or ensure relative paths work:
```go
// In master/scheduler/chunk_generator.go and worker/engine/wordlist.go
// Ensure wordlist paths are either:
// 1. Absolute paths mounted in containers
// 2. Relative to a known base directory
```

---

### 1.5 Chunk Status Update Uses Wrong Column Name
**Severity:** CRITICAL  
**Location:** `master/storage/chunks.go`

**Issue:**
- Schema uses `start_index` and `end_index` (snake_case)
- Code uses `start` and `end` (camelCase) in INSERT statement
- This will cause SQL errors

**Impact:**
- Chunk insertion will fail
- No chunks can be created

**Fix:**
```go
// master/storage/chunks.go line 11
// Change:
INSERT INTO chunks (id, task_id, start, "end", length, status)
// To:
INSERT INTO chunks (id, task_id, start_index, end_index, length, status)
```

Also update the SELECT statements to use correct column names.

---

## 2. MEDIUM-PRIORITY ISSUES

### 2.1 No Database Connection Pooling Configuration
**Severity:** MEDIUM  
**Location:** `master/storage/db.go`

**Issue:**
- Database connection uses default pool settings
- No `SetMaxOpenConns`, `SetMaxIdleConns`, or `SetConnMaxLifetime`
- Under load, may exhaust connections or have poor performance

**Fix:**
```go
func Open(conn string) *Store {
    db, err := sql.Open("postgres", conn)
    if err != nil {
        log.Fatal("failed to open db:", err)
    }
    
    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)
    
    if err := db.Ping(); err != nil {
        log.Fatal("failed to ping db:", err)
    }
    return &Store{DB: db}
}
```

---

### 2.2 CORS Allows All Origins
**Severity:** MEDIUM  
**Location:** `master/api/server.go`

**Issue:**
- CORS middleware sets `Access-Control-Allow-Origin: *`
- Allows any website to make requests to the API
- Security risk in production

**Fix:**
```go
// Use environment variable for allowed origins
allowedOrigin := getenv("DHC_CORS_ORIGIN", "http://localhost:3000")
w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
```

---

### 2.3 No TLS for gRPC
**Severity:** MEDIUM  
**Location:** `worker/grpc/client.go`, `master/grpc/server.go`

**Issue:**
- gRPC uses `insecure.NewCredentials()`
- All worker-master communication is unencrypted
- Not suitable for production

**Fix:**
- Implement TLS certificates for gRPC
- Use `credentials.NewTLS()` on both client and server
- Document certificate generation and deployment

---

### 2.4 Chunk Retry Logic Not Implemented
**Severity:** MEDIUM  
**Location:** `db/schema.sql`, `master/storage/chunks.go`

**Issue:**
- Schema has `retry_count` and `max_retries` columns
- No code uses these fields
- Failed chunks are never retried

**Impact:**
- If a worker crashes mid-chunk, chunk may be lost
- No automatic recovery mechanism

**Fix:**
- Implement background job to detect stale assigned chunks
- Reset chunks that have been assigned > 5 minutes without completion
- Increment retry_count and reassign if under max_retries

---

### 2.5 No Worker Health Monitoring/Cleanup
**Severity:** MEDIUM  
**Location:** `master/storage/workers.go`

**Issue:**
- No automatic cleanup of dead workers
- Workers that haven't sent heartbeat in X minutes should be marked inactive
- Stale worker records accumulate

**Fix:**
- Add background goroutine in master to periodically check `last_seen`
- Mark workers as inactive if `last_seen > 5 minutes`
- Optionally reassign chunks from dead workers

---

### 2.6 Missing Input Validation
**Severity:** MEDIUM  
**Location:** `master/api/handlers.go`

**Issue:**
- No validation for hash format (should be hex string)
- No validation for hash_type (should be from allowed list)
- No validation for charset (should be non-empty for brute mode)
- No validation for wordlist path (should exist and be readable)

**Fix:**
Add validation functions:
```go
func validateHash(hash, hashType string) error {
    // Check hash is valid hex
    // Check hashType is supported
    // Check hash length matches hashType
}

func validateTaskRequest(req *CreateTaskRequest) error {
    // Validate all fields based on mode
}
```

---

### 2.7 Task Status Not Updated on Creation
**Severity:** MEDIUM  
**Location:** `master/api/handlers.go`

**Issue:**
- Task is created with status `'running'` (line 128)
- But `started_at` timestamp is never set
- Schema has `started_at` but it remains NULL

**Fix:**
```go
// In CreateTask function, after task creation:
_, err = s.Store.DB.Exec(`
    UPDATE tasks SET started_at = now() WHERE id = $1
`, task.ID)
```

---

### 2.8 Error Handling in Chunk Assignment
**Severity:** MEDIUM  
**Location:** `master/storage/chunks.go`

**Issue:**
- `AssignNextChunk` returns `sql.ErrNoRows` when no chunks available
- gRPC handler doesn't distinguish between "no chunks" and "database error"
- Both cases return the same response

**Fix:**
```go
// In AssignNextChunk, return custom error type:
type NoChunksAvailable struct{}
func (e NoChunksAvailable) Error() string { return "no chunks available" }

// In handler, check error type:
if err != nil {
    if errors.Is(err, sql.ErrNoRows) || errors.As(err, &NoChunksAvailable{}) {
        return &pb.ChunkResponse{Assigned: false}, nil
    }
    return &pb.ChunkResponse{}, err
}
```

---

## 3. MINOR IMPROVEMENTS

### 3.1 Missing Graceful Shutdown for Servers
**Location:** `master/main.go`, `master/api/server.go`, `master/grpc/server.go`

**Issue:**
- Servers don't implement graceful shutdown
- Active requests may be terminated abruptly

**Fix:**
- Use `http.Server.Shutdown()` for REST API
- Use `grpc.Server.GracefulStop()` for gRPC
- Wait for active requests to complete before exit

---

### 3.2 No Request Timeout Configuration
**Location:** `master/api/server.go`

**Issue:**
- HTTP server has no read/write timeouts
- Slow clients can hold connections indefinitely

**Fix:**
```go
server := &http.Server{
    Addr:         addr,
    Handler:      handler,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

---

### 3.3 Missing Structured Logging
**Location:** All files

**Issue:**
- Uses standard `log` package
- No log levels, structured fields, or correlation IDs
- Difficult to debug in production

**Recommendation:**
- Consider using `logrus`, `zap`, or similar
- Add request IDs for tracing
- Use appropriate log levels (DEBUG, INFO, WARN, ERROR)

---

### 3.4 No Metrics/Telemetry
**Location:** All files

**Issue:**
- No metrics collection (Prometheus, etc.)
- Cannot monitor system health, performance, or errors

**Recommendation:**
- Add metrics for: chunk assignment rate, task completion rate, worker count, hash rate
- Expose metrics endpoint for monitoring

---

### 3.5 Frontend API Error Handling
**Location:** `frontend/src/lib/api.ts`

**Issue:**
- Errors are thrown but not always handled gracefully
- No retry logic for transient failures
- User sees raw error messages

**Fix:**
- Add error handling in components
- Implement retry logic with exponential backoff
- Show user-friendly error messages

---

### 3.6 Missing API Rate Limiting
**Location:** `master/api/server.go`

**Issue:**
- No rate limiting on task creation endpoint
- Malicious users could create thousands of tasks

**Recommendation:**
- Add rate limiting middleware
- Limit task creation per IP/user

---

### 3.7 No Database Migration System
**Location:** Project root

**Issue:**
- Schema is applied via init script
- No versioned migrations
- Difficult to update schema in production

**Recommendation:**
- Use migration tool (golang-migrate, etc.)
- Version all schema changes

---

## 4. FINAL PRODUCTION-READINESS CHECKLIST

### Database & Schema
- [ ] **CRITICAL:** Fix chunk status enum mismatch (pending/queued, done/completed)
- [ ] **CRITICAL:** Fix results table column name (cracked_at vs finished_at)
- [ ] **CRITICAL:** Fix chunk column names (start_index/end_index vs start/end)
- [ ] Configure connection pooling
- [ ] Add database migration system
- [ ] Test schema initialization

### Task & Chunk Management
- [ ] **CRITICAL:** Implement task completion check when all chunks done
- [ ] **CRITICAL:** Mount wordlist files in Docker
- [ ] Implement chunk retry logic
- [ ] Add worker health monitoring
- [ ] Update task started_at timestamp

### Security
- [ ] Restrict CORS to specific origins
- [ ] Implement TLS for gRPC
- [ ] Add input validation for all endpoints
- [ ] Add rate limiting
- [ ] Review and secure environment variables

### Error Handling & Resilience
- [ ] Improve error handling in chunk assignment
- [ ] Add graceful shutdown for all servers
- [ ] Add request timeouts
- [ ] Implement retry logic for transient failures

### Monitoring & Observability
- [ ] Add structured logging
- [ ] Add metrics collection
- [ ] Add health check endpoints
- [ ] Set up alerting

### Testing
- [ ] Add unit tests for critical paths
- [ ] Add integration tests
- [ ] Test end-to-end workflow
- [ ] Load testing

### Documentation
- [ ] Update README with production deployment steps
- [ ] Document environment variables
- [ ] Document TLS certificate setup
- [ ] Add architecture diagram

---

## Summary

**Total Issues Found:** 20+
- **Critical:** 5 (must fix before deployment)
- **Medium:** 8 (should fix before deployment)
- **Minor:** 7+ (nice to have)

**Estimated Fix Time:**
- Critical issues: 4-6 hours
- Medium issues: 8-12 hours
- Minor improvements: 8-16 hours

**Recommendation:** **DO NOT DEPLOY** until critical issues are resolved. The system will not function correctly with the current schema/code mismatches.

---

## Priority Fix Order

1. Fix chunk status enum mismatch (1.1)
2. Fix results table column (1.2)
3. Fix chunk column names (1.5)
4. Add task completion logic (1.3)
5. Mount wordlist files (1.4)
6. Configure connection pooling (2.1)
7. Restrict CORS (2.2)
8. Add input validation (2.6)
9. Implement retry logic (2.4)
10. Add worker health monitoring (2.5)

