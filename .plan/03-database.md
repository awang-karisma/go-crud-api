# Database Configuration (PostgreSQL/Supabase)

## Connection Details

### Supabase Direct Connection
```
Host: [project-id].supabase.co
Port: 5432
Database: postgres
Schema: public
SSL Mode: require
```

### Environment Variables (.env)
```env
# Database
DB_HOST=[project-id].supabase.co
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=[your-password]
DB_NAME=postgres
DB_SSLMODE=require
DB_TIMEZONE=UTC

# Application
PORT=3000
ENV=development
```

## Database Connection Code

### internal/database/postgres.go

```go
package database

import (
    "fmt"
    "log"
    "os"
    "time"

    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

type Config struct {
    Host     string
    Port     int
    User     string
    Password string
    Name     string
    SSLMode  string
    Timezone string
}

func LoadConfig() *Config {
    return &Config{
        Host:     os.Getenv("DB_HOST"),
        Port:     5432,
        User:     os.Getenv("DB_USER"),
        Password: os.Getenv("DB_PASSWORD"),
        Name:     os.Getenv("DB_NAME"),
        SSLMode:  os.Getenv("DB_SSLMODE"),
        Timezone: os.Getenv("DB_TIMEZONE"),
    }
}

func Connect(cfg *Config) (*sqlx.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode, cfg.Timezone,
    )

    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(5 * time.Minute)

    // Test connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    log.Println("Successfully connected to PostgreSQL database")
    return db, nil
}
```

## Connection Pool Tuning

- **MaxOpenConns**: 25 (maximum open connections)
- **MaxIdleConns**: 5 (maximum idle connections)
- **ConnMaxLifetime**: 5 minutes (connection lifetime)
