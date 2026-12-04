# Database Schema

## Initial Setup

The database schema is automatically initialized when the PostgreSQL container is first created. The `schema.sql` file is mounted to `/docker-entrypoint-initdb.d/schema.sql` and runs automatically.

## Schema Files

- `schema.sql` - Complete database schema (run on first initialization)
- `migrations/` - Versioned migration scripts for updating existing databases
  - `001_add_chunk_indices.sql` - Adds start_index, end_index, and length columns
  - `002_change_chunk_id_to_text.sql` - Changes chunks.id from UUID to TEXT
  - `003_change_task_id_to_uuid.sql` - Changes tasks.id from TEXT to UUID with auto-generation

## Migrations

If you encounter errors like `column c.start_index does not exist` or `invalid input syntax for type uuid`, it means your database was created before the schema was updated. You have two options:

### Option 1: Recreate the Database (Recommended for Development)

Drop and recreate the database volume:

```bash
docker-compose down -v
docker-compose up -d db
# Wait for database to be ready, then start other services
docker-compose up -d
```

### Option 2: Apply Migration Scripts

If you have existing data you want to keep, run the migrations in order:

```bash
# Copy migration files to container
docker cp db/migrations/001_add_chunk_indices.sql $(docker-compose ps -q db):/tmp/
docker cp db/migrations/002_change_chunk_id_to_text.sql $(docker-compose ps -q db):/tmp/

# Run migrations
docker-compose exec db psql -U dhc_user -d dhc -f /tmp/001_add_chunk_indices.sql
docker-compose exec db psql -U dhc_user -d dhc -f /tmp/002_change_chunk_id_to_text.sql
```

**Note:** Migration 002 changes the chunks.id column from UUID to TEXT. If you have existing chunks, you'll need to handle data migration separately.

