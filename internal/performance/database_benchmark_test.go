package performance

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// mockDatabaseConfig represents database configuration for benchmarking
type mockDatabaseConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// BenchmarkDatabaseConnection tests database connection performance
func BenchmarkDatabaseConnection(b *testing.B) {
	// Skip if no database available
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := db.Ping()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkDatabaseConnectionPool tests connection pool performance
func BenchmarkDatabaseConnectionPool(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			err := db.Ping()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkDatabaseQuery tests simple query performance
func BenchmarkDatabaseQuery(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		rows, err := db.Query("SELECT 1")
		if err != nil {
			b.Fatal(err)
		}
		rows.Close()
	}
}

// BenchmarkDatabaseQueryWithContext tests query performance with context
func BenchmarkDatabaseQueryWithContext(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		rows, err := db.QueryContext(ctx, "SELECT 1")
		if err != nil {
			b.Fatal(err)
		}
		rows.Close()
	}
}

// BenchmarkDatabasePreparedStatement tests prepared statement performance
func BenchmarkDatabasePreparedStatement(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	stmt, err := db.Prepare("SELECT $1")
	if err != nil {
		b.Fatal(err)
	}
	defer stmt.Close()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		rows, err := stmt.Query(i)
		if err != nil {
			b.Fatal(err)
		}
		rows.Close()
	}
}

// BenchmarkDatabaseTransaction tests transaction performance
func BenchmarkDatabaseTransaction(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		tx, err := db.Begin()
		if err != nil {
			b.Fatal(err)
		}

		_, err = tx.Exec("SELECT 1")
		if err != nil {
			tx.Rollback()
			b.Fatal(err)
		}

		err = tx.Commit()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkConnectionPoolConfigurations tests different pool configurations
func BenchmarkConnectionPoolConfigurations(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	configs := []mockDatabaseConfig{
		{MaxOpenConns: 5, MaxIdleConns: 2, ConnMaxLifetime: time.Minute, ConnMaxIdleTime: 30 * time.Second},
		{MaxOpenConns: 10, MaxIdleConns: 5, ConnMaxLifetime: 2 * time.Minute, ConnMaxIdleTime: time.Minute},
		{MaxOpenConns: 25, MaxIdleConns: 10, ConnMaxLifetime: 5 * time.Minute, ConnMaxIdleTime: 2 * time.Minute},
		{MaxOpenConns: 50, MaxIdleConns: 20, ConnMaxLifetime: 10 * time.Minute, ConnMaxIdleTime: 5 * time.Minute},
	}

	for i, config := range configs {
		b.Run(fmt.Sprintf("Config-%d-MaxOpen:%d-MaxIdle:%d", i, config.MaxOpenConns, config.MaxIdleConns), func(b *testing.B) {
			db, err := sql.Open("postgres", dsn)
			if err != nil {
				b.Skip("Database not available for benchmarking")
			}
			defer db.Close()

			db.SetMaxOpenConns(config.MaxOpenConns)
			db.SetMaxIdleConns(config.MaxIdleConns)
			db.SetConnMaxLifetime(config.ConnMaxLifetime)
			db.SetConnMaxIdleTime(config.ConnMaxIdleTime)

			if err := db.Ping(); err != nil {
				b.Skip("Database not reachable for benchmarking")
			}

			b.ResetTimer()
			b.ReportAllocs()

			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					err := db.Ping()
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

// BenchmarkConcurrentDatabaseOperations tests concurrent database access
func BenchmarkConcurrentDatabaseOperations(b *testing.B) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Skip("Database not available for benchmarking")
	}
	defer db.Close()

	// Optimize for concurrent access
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		b.Skip("Database not reachable for benchmarking")
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			// Simulate typical database operations
			tx, err := db.Begin()
			if err != nil {
				b.Fatal(err)
			}

			rows, err := tx.Query("SELECT 1 UNION SELECT 2 UNION SELECT 3")
			if err != nil {
				tx.Rollback()
				b.Fatal(err)
			}

			for rows.Next() {
				var val int
				if err := rows.Scan(&val); err != nil {
					rows.Close()
					tx.Rollback()
					b.Fatal(err)
				}
			}
			rows.Close()

			if err := tx.Commit(); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// TestDatabaseConnectionPoolOptimization tests connection pool optimization
func TestDatabaseConnectionPoolOptimization(t *testing.T) {
	dsn := "postgres://maagi_user:maagi_password@localhost:5432/maagi_db?sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Database not available for testing")
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Database not reachable for testing")
	}

	// Test different connection pool configurations
	configs := []struct {
		name            string
		maxOpen         int
		maxIdle         int
		connMaxLifetime time.Duration
	}{
		{"Small", 5, 2, time.Minute},
		{"Medium", 15, 5, 3 * time.Minute},
		{"Large", 30, 10, 5 * time.Minute},
	}

	for _, config := range configs {
		t.Run(config.name, func(t *testing.T) {
			db.SetMaxOpenConns(config.maxOpen)
			db.SetMaxIdleConns(config.maxIdle)
			db.SetConnMaxLifetime(config.connMaxLifetime)

			start := time.Now()

			// Perform multiple operations
			for i := 0; i < 10; i++ {
				if err := db.Ping(); err != nil {
					t.Fatal(err)
				}
			}

			duration := time.Since(start)
			t.Logf("Configuration %s completed in %v", config.name, duration)

			// Verify connection stats
			stats := db.Stats()
			t.Logf("Connection stats - OpenConnections: %d, InUse: %d, Idle: %d",
				stats.OpenConnections, stats.InUse, stats.Idle)
		})
	}
}