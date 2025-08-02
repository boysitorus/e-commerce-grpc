package database

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"log"
)

func ConnectDB(ctx context.Context, connStr string) *sql.DB {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Panic(err)
	}
	if err := db.PingContext(ctx); err != nil {
		log.Panic(err)
	}

	return db
}
