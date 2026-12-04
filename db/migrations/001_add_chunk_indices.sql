-- ============================================================================
-- Migration: Add start_index and end_index columns to chunks table
-- ============================================================================
-- 
-- This migration adds the start_index and end_index columns to the chunks
-- table for existing databases that were created before these columns were
-- added to the schema.
--
-- Migration ID: 001
-- Created: 2025-12-17
-- ============================================================================

-- Add start_index column if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name = 'chunks' 
        AND column_name = 'start_index'
    ) THEN
        ALTER TABLE chunks ADD COLUMN start_index BIGINT;
        -- Set default for existing rows
        UPDATE chunks SET start_index = 0 WHERE start_index IS NULL;
        ALTER TABLE chunks ALTER COLUMN start_index SET NOT NULL;
        RAISE NOTICE 'Added start_index column to chunks table';
    ELSE
        RAISE NOTICE 'start_index column already exists';
    END IF;
END $$;

-- Add end_index column if it doesn't exist
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name = 'chunks' 
        AND column_name = 'end_index'
    ) THEN
        ALTER TABLE chunks ADD COLUMN end_index BIGINT;
        -- Set default for existing rows
        UPDATE chunks SET end_index = 0 WHERE end_index IS NULL;
        ALTER TABLE chunks ALTER COLUMN end_index SET NOT NULL;
        RAISE NOTICE 'Added end_index column to chunks table';
    ELSE
        RAISE NOTICE 'end_index column already exists';
    END IF;
END $$;

-- Add length column if it doesn't exist (optional, nullable)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_schema = 'public' 
        AND table_name = 'chunks' 
        AND column_name = 'length'
    ) THEN
        ALTER TABLE chunks ADD COLUMN length INT;
        RAISE NOTICE 'Added length column to chunks table';
    ELSE
        RAISE NOTICE 'length column already exists';
    END IF;
END $$;

