# Database Migrations (golang-migrate)

## Migration Files Location
```
/workspaces/src/crud-api/migrations/
├── 001_create_table.up.sql
└── 001_create_table.down.sql
```

## Migration 001: Create crud_example Table

### migrations/001_create_table.up.sql
```sql
CREATE TABLE IF NOT EXISTS crud_example (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index for name field
CREATE INDEX IF NOT EXISTS idx_crud_example_name ON crud_example(name);

-- Create index for status field
CREATE INDEX IF NOT EXISTS idx_crud_example_status ON crud_example(status);
```

### migrations/001_create_table.down.sql
```sql
DROP TABLE IF EXISTS crud_example CASCADE;
```

## Running Migrations

### Using golang-migrate CLI
```bash
# Run migrations up
migrate -path migrations -database "postgresql://user:password@host:5432/dbname?sslmode=require" up

# Run migrations down (rollback)
migrate -path migrations -database "postgresql://user:password@host:5432/dbname?sslmode=require" down

# Run specific number of migrations
migrate -path migrations -database "postgresql://user:password@host:5432/dbname?sslmode=require" goto 2
```

### Using Go Code
```go
import "github.com/golang-migrate/migrate/v4"

m, err := migrate.New(
    "file:///path/to/migrations",
    "postgresql://user:password@host:5432/dbname?sslmode=require",
)
if err != nil {
    log.Fatal(err)
}
if err := m.Up(); err != nil {
    log.Fatal(err)
}
```

### Using Makefile
```makefile
migrate-up:
    migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
    migrate -path migrations -database "$$DATABASE_URL" down

migrate-create:
    migrate create -ext sql -dir migrations -seq $(name)
```

## Seed Data (Optional)

Create a separate seed migration if needed:
```
migrations/002_seed_data.up.sql
migrations/002_seed_data.down.sql
```
