package postgres

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v4/pgxpool"
)

var (
	once     sync.Once
	instance *pgxpool.Pool
)

func connect() (*pgxpool.Pool, error) {
	connString := "postgres://postgres:postgres@localhost:5432/urlshortener?sslmode=disable"
	return pgxpool.Connect(context.Background(), connString)
}

func GetDbInstance() *pgxpool.Pool {
	once.Do(
		func() {
			var err error
			instance, err = connect()
			if err != nil {
				panic("DB connection failed")
			}
		})
	return instance
}
