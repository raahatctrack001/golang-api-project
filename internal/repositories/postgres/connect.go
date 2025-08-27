package postgres

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

// ConnectPostgres initializes DB connection pool
func ConnectPostgres(url string) {
	var err error
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	DB, err = pgxpool.New(ctx, url)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}

	// Verify connection
	err = DB.Ping(ctx)
	if err != nil {
		log.Fatalf("Could not ping database: %v", err)
	}

	log.Println("✅ Connected to PostgreSQL successfully")
}
