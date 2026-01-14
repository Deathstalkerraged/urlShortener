package postgres

import (
	"context"

	"github.com/Deathstalkerraged/urlShortener/models"
	"github.com/jackc/pgx/v4/pgxpool"
)

type PostgresRepo struct {
	DB *pgxpool.Pool
}

type IUrlRepository interface {
	Save(context.Context, models.URL) error
	GetByShortenedUrl(context.Context, string) (string, error)
}

func (pgRepo *PostgresRepo) Save(ctx context.Context, url models.URL) error {
	println("entered here")
	_, err := pgRepo.DB.Exec(ctx, "INSERT INTO url (long_url, short_url) VALUES($1,$2)", url.LongURL, url.ShortURL)
	if err != nil {
		return err
	}
	return nil
}

func (pgRepo *PostgresRepo) GetByShortenedUrl(ctx context.Context, shortUrl string) (string, error) {
	var queryResult string
	err := pgRepo.DB.QueryRow(context.Background(), "select long_url from url where short_url = $1", shortUrl).Scan(&queryResult)
	if err != nil {
	}

	println(queryResult)
	return queryResult, nil
}
