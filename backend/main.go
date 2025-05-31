package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/migrate"
	projectsapi "github.com/boeders/svelte-timer-backend/internal/projects_api"
	usersapi "github.com/boeders/svelte-timer-backend/internal/users_api"
	workitemsapi "github.com/boeders/svelte-timer-backend/internal/workitems_api"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/joho/godotenv"
)

func main() {
	// Prepare environment variables.
	godotenv.Load()
	appEnv, envFound := os.LookupEnv("APP_ENVIRONMENT")
	if !envFound {
		log.Fatalln("Could not find environment variable containing app environment")
		os.Exit(-1)
	}

	clerkKey, envFound := os.LookupEnv("CLERK_KEY")
	if !envFound {
		log.Fatalln("Could not find environment variable containing clerk api key string")
		os.Exit(-1)
	}

	postgresDsn, envFound := os.LookupEnv("POSTGRES_DSN")
	if !envFound {
		log.Fatalln("Could not find environment variable containing postgres connection string")
		os.Exit(-1)
	}

	// Prepare clerk client
	clerk.SetKey(clerkKey)

	// Prepare db client.
	client := openConnection(postgresDsn)
	defer client.Close()
	updateDBSchema(client)

	// Prepare http api client.
	app := fiber.New()
	app.Use(cors.New())
	app.Use(logger.New())

	if appEnv == "production" {
		app.Use(limiter.New(
			limiter.Config{
				Max:        60,
				Expiration: 5 * time.Minute,
			},
		))
		app.Use(limiter.New(
			limiter.Config{
				Max:        200,
				Expiration: 1 * time.Hour,
			},
		))
	}

	// Attach http routes to the api client.
	baseGroup := app.Group("/api/v1")
	// authGroup := baseGroup.Group("/auth")
	// authService := authapi.NewService()
	// authapi.New(authGroup, authService)
	baseGroup.Use(adaptor.HTTPMiddleware(clerkhttp.WithHeaderAuthorization()))
	usersGroup := baseGroup.Group("/users")
	projectsGroup := usersGroup.Group("/:userid/projects")
	workItemsGroup := usersGroup.Group("/:userid/workitems")
	usersRepository := usersapi.NewRepository((client))
	usersapi.New(usersGroup, usersRepository)
	projectsapi.New(projectsGroup, projectsapi.NewRepository(client))
	workitemsapi.New(workItemsGroup, workitemsapi.NewRepository(client))

	webhookGroup := app.Group("/api/v1/webhooks")
	usersapi.NewWebhooksApi(webhookGroup, usersRepository)

	app.Listen(":8080")
}

// Open an ent database client using a postgres connection string.
// The ent client will be using a custom sql driver using PGX/V5.
func openConnection(databaseUrl string) *ent.Client {
	db, err := sql.Open("pgx", databaseUrl)
	if err != nil {
		log.Fatal(err)
	}
	drv := entsql.OpenDB(dialect.Postgres, db)
	return ent.NewClient(ent.Driver(drv))
}

// Update the schema in the database used by the ent Client.
func updateDBSchema(client *ent.Client) {
	ctx := context.Background()
	err := client.Schema.Create(
		ctx,
		migrate.WithDropIndex(true),
		migrate.WithDropColumn(true),
	)
	log.Println("Updated schema for db")
	if err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}
}
