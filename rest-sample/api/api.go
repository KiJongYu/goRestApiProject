package api

import (
	"log"
	"rest-sample/gateway"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

type Api struct {
	repository gateway.Repository
	cache      gateway.Cache
	config     *Config
}

type Config struct {
	Port           int
	RicType        string
	SessionTimeout time.Duration
	RegionPrefix   string
	Region         string
	ServiceApiKey  string
	Phase          string
}

func NewApi(repository gateway.Repository, cache gateway.Cache, config *Config) *Api {
	return &Api{
		repository: repository,
		cache:      cache,
		config:     config,
	}
}

type Response struct {
	ResultCode string      `json:"resultCode" structs:"resultCode"`
	Result     interface{} `json:"result" structs:"result"`
}

func (a *Api) Listen() {
	app := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
	})

	app.Use(errorHandler)

	app.Get("/", func(fiberCtx *fiber.Ctx) error {
		_ = fiberCtx.JSON(Response{Result: "ok"})
		return nil
	})

	// health check
	app.Get("/health/readiness", func(fiberCtx *fiber.Ctx) error {
		err := a.cache.Ping()
		if err != nil {
			_ = fiberCtx.JSON(Response{Result: "Redis ServiceUnavailable"})
			return err
		}
		_ = fiberCtx.JSON(Response{Result: "ok"})
		return nil
	})

	serviceGroup := app.Group("/v1/service")
	serviceGroup.Get("/homes", a.Decorator(a.GetHomes))
	serviceGroup.Get("/homes/:Id", a.Decorator(a.GetHome))

	log.Fatal(app.Listen(":" + strconv.Itoa(a.config.Port)))
}
