package repository

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)


type DB struct {
	Pool *pgxpool.Pool
}


func NewDatabase(databaseURL string) *DB {

	pool, err := pgxpool.New(
		context.Background(),
		databaseURL,
	)

	if err != nil {
		log.Fatal("Database connection failed")
	}


	return &DB{
		Pool: pool,
	}
}
