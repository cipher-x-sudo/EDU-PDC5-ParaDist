-- ============================================================================
-- Distributed Hash Cracker (DHC) - Production Database Schema
-- ============================================================================
-- 
-- This schema defines the complete database structure for the DHC system.
-- It is automatically applied when the PostgreSQL container is first created.
--
-- Schema Version: 1.0
-- Last Updated: 2025-12-17
-- ============================================================================

-- Enable UUID generation extension
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ============================================================================
-- ENUM TYPES
-- ============================================================================

-- Task execution mode: brute-force or wordlist-based cracking
CREATE TYPE task_mode AS ENUM (
    'brute',      -- Brute-force attack using character set
    'wordlist'    -- Dictionary attack using wordlist file
);

-- Task lifecycle status
CREATE TYPE task_status AS ENUM (
    'pending',    -- Task created but not yet started
    'running',    -- Task is actively being processed
    'completed',  -- Task finished (hash found or all chunks processed)
    'failed',     -- Task failed due to error
    'cancelled'   -- Task was manually cancelled
);

-- Chunk processing status
CREATE TYPE chunk_status AS ENUM (
    'pending',    -- Chunk created, waiting for assignment
    'assigned',   -- Chunk assigned to a worker, being processed
    'done',       -- Chunk completed successfully
    'failed'      -- Chunk processing failed
);

-- ============================================================================
-- TASKS TABLE
-- ============================================================================
-- 
-- Stores hash cracking tasks submitted by users.
-- Each task defines a target hash and the strategy to crack it.
--
CREATE TABLE tasks (
    -- Primary identifier (auto-generated UUID)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Target hash and algorithm
    hash TEXT NOT NULL,
    hash_type TEXT NOT NULL CHECK (hash_type IN ('md5', 'sha1', 'sha256', 'ntlm')),

    -- Execution mode and configuration
    mode task_mode NOT NULL,

    -- Brute-force configuration (required when mode='brute')
    charset TEXT,
    min_length INT CHECK (min_length >= 1),
    max_length INT CHECK (max_length >= min_length),

    -- Wordlist configuration (required when mode='wordlist')
    wordlist TEXT,

    -- Lifecycle tracking
    status task_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    started_at TIMESTAMP,
    finished_at TIMESTAMP
);

-- ============================================================================
-- CHUNKS TABLE
-- ============================================================================
--
-- Stores work units (chunks) that divide tasks for parallel processing.
-- Each chunk represents a range of candidates to test:
--   - For brute-force: start_index/end_index are keyspace indices
--   - For wordlist: start_index/end_index are line numbers in the wordlist
--
CREATE TABLE chunks (
    -- Primary identifier (user-provided, format: "{taskID}-{mode}-{params}-{index}")
    id TEXT PRIMARY KEY,

    -- Foreign key to parent task
    task_id UUID NOT NULL
        REFERENCES tasks(id)
        ON DELETE CASCADE,

    -- Work range definition
    start_index BIGINT NOT NULL,
    end_index BIGINT NOT NULL,
    length INT,  -- Number of candidates/lines in this chunk

    -- Scheduling and assignment
    status chunk_status NOT NULL DEFAULT 'pending',
    assigned_worker TEXT,
    assigned_at TIMESTAMP,

    -- Progress tracking (for long-running chunks)
    last_progress BIGINT NOT NULL DEFAULT 0,

    -- Fault tolerance and retry logic
    retry_count INT NOT NULL DEFAULT 0,
    max_retries INT NOT NULL DEFAULT 3,

    -- Metadata
    updated_at TIMESTAMP NOT NULL DEFAULT now(),

    -- Ensure end_index >= start_index
    CHECK (end_index >= start_index)
);

-- ============================================================================
-- WORKERS TABLE
-- ============================================================================
--
-- Tracks registered worker nodes and their health status.
-- Workers periodically send heartbeats to update last_seen and hash_rate.
--
CREATE TABLE workers (
    -- Primary identifier (worker-provided)
    id TEXT PRIMARY KEY,

    -- Lifecycle tracking
    first_seen TIMESTAMP NOT NULL DEFAULT now(),
    last_seen TIMESTAMP NOT NULL DEFAULT now(),

    -- Status and performance
    status TEXT NOT NULL DEFAULT 'active',
    hash_rate BIGINT,  -- Current hashing performance (hashes/second)
    current_task TEXT  -- Currently assigned task ID (for monitoring)
);

-- ============================================================================
-- RESULTS TABLE
-- ============================================================================
--
-- Stores the final outcome of completed tasks.
-- One row per task, created when the hash is found or all chunks complete.
--
CREATE TABLE results (
    -- Foreign key to task (one-to-one relationship)
    task_id UUID PRIMARY KEY
        REFERENCES tasks(id)
        ON DELETE CASCADE,

    -- Result data
    found BOOLEAN NOT NULL,
    plaintext TEXT,  -- Recovered password (NULL if not found)

    -- Statistics
    total_candidates BIGINT,  -- Total candidates tested across all chunks
    cracked_at TIMESTAMP NOT NULL DEFAULT now()
);

-- ============================================================================
-- INDEXES (PERFORMANCE OPTIMIZATION)
-- ============================================================================

-- Fast lookup of pending chunks for worker assignment
-- Partial index for better performance on common query pattern
CREATE INDEX idx_chunks_pending
ON chunks(status)
WHERE status = 'pending';

-- Task-level chunk queries (for progress tracking)
CREATE INDEX idx_chunks_task_id
ON chunks(task_id);

-- Worker assignment queries
CREATE INDEX idx_chunks_assigned_worker
ON chunks(assigned_worker)
WHERE status = 'assigned';

-- Worker health monitoring (find stale workers)
CREATE INDEX idx_workers_last_seen
ON workers(last_seen);

-- Task status queries
CREATE INDEX idx_tasks_status
ON tasks(status);

-- Task creation time (for ordering)
CREATE INDEX idx_tasks_created_at
ON tasks(created_at DESC);

-- ============================================================================
-- CONSTRAINTS (DATA INTEGRITY)
-- ============================================================================

-- Ensure mode-specific fields are present when required
ALTER TABLE tasks
ADD CONSTRAINT task_mode_fields_check
CHECK (
    (mode = 'brute' AND charset IS NOT NULL AND min_length IS NOT NULL AND max_length IS NOT NULL)
    OR
    (mode = 'wordlist' AND wordlist IS NOT NULL)
);

-- ============================================================================
-- COMMENTS (DOCUMENTATION)
-- ============================================================================

COMMENT ON TABLE tasks IS 'Hash cracking tasks submitted by users';
COMMENT ON TABLE chunks IS 'Work units that divide tasks for parallel processing';
COMMENT ON TABLE workers IS 'Registered worker nodes in the distributed system';
COMMENT ON TABLE results IS 'Final outcomes of completed tasks';

COMMENT ON COLUMN chunks.start_index IS 'Starting index of work range (keyspace index for brute-force, line number for wordlist)';
COMMENT ON COLUMN chunks.end_index IS 'Ending index of work range (inclusive)';
COMMENT ON COLUMN chunks.length IS 'Number of candidates/lines in this chunk';
COMMENT ON COLUMN workers.hash_rate IS 'Current hashing performance in hashes per second';
COMMENT ON COLUMN results.total_candidates IS 'Total number of password candidates tested across all chunks';
