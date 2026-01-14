package main

import (
	"github.com/Deathstalkerraged/urlShortener/handler"
	"github.com/Deathstalkerraged/urlShortener/http"
	"github.com/Deathstalkerraged/urlShortener/repository/postgres"
	"github.com/Deathstalkerraged/urlShortener/repository/redisClient"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	db := postgres.GetDbInstance()
	var cache = &redisClient.RedisRepository{
		RedisClient: redisClient.GetRedisCLient(),
	}

	urlRepo := postgres.PostgresRepo{
		DB: db,
	}

	urlHandler := handler.URLHandler{
		UrlRepo:   &urlRepo,
		CacheRepo: cache,
	}

	handlers := http.Handlers{
		UrlHandler: &urlHandler,
	}

	http.RegisterRoutes(e, handlers)
	e.Start(":8080")
}
