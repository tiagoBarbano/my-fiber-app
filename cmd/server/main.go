package main

import (
	"runtime"

	"my-fiber-app/pkg/config"
	"my-fiber-app/pkg/mongo"
	"my-fiber-app/pkg/redis"
	"my-fiber-app/pkg/telemetry"
	"my-fiber-app/router"

	"github.com/gofiber/contrib/swagger"
	"github.com/gofiber/fiber/v2"
)

func main() {
	runtime.GOMAXPROCS(1)
	config.LoadEnv()

	// telemetry.InitTracing(context.Background()) // <--- adiciona o tracer
	mongo.Connect()
	redis.Connect()

	app := fiber.New()
	// app.Use(otelfiber.Middleware())
	telemetry.InitMetrics(app)

	router.SetupRoutes(app)

	cfg := swagger.Config{
		BasePath: "/",
		FilePath: "./docs/swagger.json",
		Path:     "swagger",
		Title:    "Swagger API Docs",
	}

	app.Use(swagger.New(cfg))
	app.Listen(":3000")
}
