package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Deathstalkerraged/urlShortener/models"
	"github.com/Deathstalkerraged/urlShortener/repository/postgres"
	"github.com/Deathstalkerraged/urlShortener/repository/redisClient"
	"github.com/labstack/echo/v4"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

type URLHandler struct {
	UrlRepo   postgres.IUrlRepository
	CacheRepo redisClient.ICache
}

func (rh *URLHandler) RegisterURL(c echo.Context) error {
	var urlReq models.RegisterUrlRequest
	ctx := context.Background()

	if err := c.Bind(&urlReq); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "invalid JSON body",
		})
	}

	shortenedURL, err := gonanoid.New(7)

	if err != nil {
		return err
	}
	url := models.URL{
		LongURL:  urlReq.URL,
		ShortURL: shortenedURL,
	}

	err = rh.UrlRepo.Save(ctx, url)
	if err != nil {
		return err
	}
	rh.CacheRepo.Set(ctx, url.ShortURL, url.LongURL, time.Second*30)

	return c.JSON(http.StatusAccepted, echo.Map{
		"short_url": shortenedURL,
	})
}

func (rh *URLHandler) Redirect(c echo.Context) error {
	ctx := context.Background()
	code := c.Param("code")

	urlFromCache := rh.CacheRepo.GetByKey(ctx, code)
	if urlFromCache != "" {
		c.Redirect(http.StatusTemporaryRedirect, urlFromCache)
	}
	redirectingUrl, err := rh.UrlRepo.GetByShortenedUrl(ctx, code)
	if err != nil {
		return err
	}

	if urlFromCache == "" {
		rh.CacheRepo.Set(ctx, code, redirectingUrl, time.Second*30)
	}
	return c.Redirect(http.StatusTemporaryRedirect, redirectingUrl)
}
