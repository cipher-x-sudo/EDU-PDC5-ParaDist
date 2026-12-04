-- ============================================================================
-- Migration: Change tasks.id from TEXT to UUID with auto-generation
-- ============================================================================
-- 
-- This migration changes the tasks.id column from TEXT to UUID with
-- automatic generation using gen_random_uuid().
--
-- WARNING: This migration will delete all existing tasks, chunks, and results
-- because TEXT task IDs cannot be converted to UUIDs. This is acceptable for
-- a development system where tasks are ephemeral.
--
-- Migration ID: 003
-- Created: 2025-12-17
-- ============================================================================

-- Check if tasks.id is TEXT type and needs to be changed
DO $$
BEGIN
    -- Check if id column exists and is TEXT type
    IF EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name = 'tasks' 
        AND column_name = 'id'
        AND data_type = 'text'
    ) THEN
        RAISE NOTICE 'Changing tasks.id from TEXT to UUID...';
        RAISE NOTICE 'WARNING: This will delete all existing tasks, chunks, and results';
        
        -- Drop foreign key constraints from dependent tables first
        ALTER TABLE chunks DROP CONSTRAINT IF EXISTS chunks_task_id_fkey;
        ALTER TABLE results DROP CONSTRAINT IF EXISTS results_task_id_fkey;
        
        -- Delete all data (tables will be empty, so type conversion is safe)
        DELETE FROM chunks;
        DELETE FROM results;
        DELETE FROM tasks;
        
        -- Drop the primary key constraint temporarily
        ALTER TABLE tasks DROP CONSTRAINT tasks_pkey;
        
        -- Change column type from TEXT to UUID
        ALTER TABLE tasks ALTER COLUMN id TYPE UUID USING gen_random_uuid();
        
        -- Add default UUID generation
        ALTER TABLE tasks ALTER COLUMN id SET DEFAULT gen_random_uuid();
        
        -- Re-add primary key constraint
        ALTER TABLE tasks ADD PRIMARY KEY (id);
        
        -- Update chunks.task_id to UUID (tables are empty after DELETE, so we can change type directly)
        -- Check if chunks table exists and task_id is TEXT
        IF EXISTS (
            SELECT 1 FROM information_schema.columns 
            WHERE table_schema = 'public' 
            AND table_name = 'chunks' 
            AND column_name = 'task_id'
            AND data_type = 'text'
        ) THEN
            ALTER TABLE chunks ALTER COLUMN task_id TYPE UUID;
        END IF;
        
        -- Update results.task_id to UUID (tables are empty after DELETE, so we can change type directly)
        IF EXISTS (
            SELECT 1 FROM information_schema.columns 
            WHERE table_schema = 'public' 
            AND table_name = 'results' 
            AND column_name = 'task_id'
            AND data_type = 'text'
        ) THEN
            ALTER TABLE results ALTER COLUMN task_id TYPE UUID;
        END IF;
        
        -- Re-add foreign key constraints
        ALTER TABLE chunks ADD CONSTRAINT chunks_task_id_fkey 
            FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE;
        ALTER TABLE results ADD CONSTRAINT results_task_id_fkey 
            FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE;
        
        RAISE NOTICE 'Successfully changed tasks.id, chunks.task_id, and results.task_id to UUID';
    ELSE
        RAISE NOTICE 'tasks.id is already UUID or does not exist - no migration needed';
    END IF;
END $$;

