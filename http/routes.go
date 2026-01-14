package http

import (
	"net/http"

	"github.com/Deathstalkerraged/urlShortener/handler"
	"github.com/labstack/echo/v4"
)

func HealthCheck(c echo.Context) error {
	return c.String(http.StatusOK, "Service is Healthy")
}

type Handlers struct {
	UrlHandler *handler.URLHandler
}

func RegisterRoutes(e *echo.Echo, handlers Handlers) {
	e.POST("/register", handlers.UrlHandler.RegisterURL)

	e.GET("/:code", handlers.UrlHandler.Redirect)

	e.GET("/", HealthCheck)
}
