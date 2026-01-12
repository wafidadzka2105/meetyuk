package main

import (
	"log"
	"ruangrapatbe/config"
	"ruangrapatbe/pkg/database"
	"ruangrapatbe/pkg/exception"
	"ruangrapatbe/routes"

	gcjson "github.com/goccy/go-json"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/etag"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	app := fiber.New(fiber.Config{
		JSONEncoder:  gcjson.Marshal,
		JSONDecoder:  gcjson.Unmarshal,
		ErrorHandler: exception.ErrHandler,
	})

	app.Use(recover.New(recover.Config{EnableStackTrace: true}))
	app.Use(compress.New(compress.Config{Level: 5}))
	app.Use(cors.New(config.Cors))
	app.Use(etag.New())
	app.Use(logger.New(logger.Config{
		Format: "${status} - ${method} ${path}\n",
	}))

	Dbconnect, _, err := database.NewMongoDBConnection(config.Dbconnect, config.Dbname)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	log.Println("MongoDB connection successful")

	routes.Init(Dbconnect)
	routes.Router(app)

	log.Println("Server running on http://localhost:5000")
	log.Fatal(app.Listen(":5000"))
}
