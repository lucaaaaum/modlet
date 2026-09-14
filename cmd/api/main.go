package main

import (
	"context"
	"log"
	"modlet/cmd/api/handlers"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/internal/infrastructure/config"
	"time"

	scalar "github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

// @title Modlet API Reference
// @version 0.0.0-alfa
// @BasePath /
func main() {
	cfg := config.Load()

	r := gin.Default()

	r.StaticFile("/openapi.json", "./docs/swagger.json")
	r.GET("/scalar", func(ctx *gin.Context) {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: "./docs/swagger.json",
			CustomOptions: scalar.CustomOptions{
				PageTitle: "Modlet API Reference",
			},
			DarkMode: true,
		})

		if err != nil {
			ctx.String(500, "failed to generate API reference: "+err.Error())
			return
		}

		ctx.Data(200, "text/html; charset=utf-8", []byte(htmlContent))
	})

	r.GET("ping", func(ctx *gin.Context) {
		ctx.String(200, "pong")
	})

	client, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database: " + err.Error())
	}
	defer client.Close()

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatal("failed to create schema resources: " + err.Error())
	}

	w := river.NewWorkers()
	if err := river.AddWorkerSafely(w, workers.NewModerationWorker(client, cfg)); err != nil {
		log.Fatal("failed to add moderation worker: " + err.Error())
	}

	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool: " + err.Error())
	}
	defer dbPool.Close()

	migrator, err := rivermigrate.New(riverpgxv5.New(dbPool), nil)
	if err != nil {
		log.Fatal("failed to create river migrator: " + err.Error())
	}

	res, err := migrator.Migrate(context.Background(), rivermigrate.DirectionUp, nil)
	if err != nil {
		log.Fatal("failed to migrate river: " + err.Error())
	}

	log.Printf("migrated river to %v", res.Versions)

	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		},
		Workers:    w,
		JobTimeout: 10 * time.Minute,
	})

	if err != nil {
		log.Fatal("failed to create river client: " + err.Error())
	}

	if err := riverClient.Start(context.Background()); err != nil {
		log.Fatal("failed to start river client: " + err.Error())
	}
	defer riverClient.Stop(context.Background())

	reportHandler := handlers.NewReportHandler(client, riverClient)

	reports := r.Group("reports")
	reports.POST("/", reportHandler.HandleRegisterReport)
	reports.GET("/:id", reportHandler.HandleGetRegisterById)

	reviewHandler := handlers.NewReviewHandler(client)

	reviews := r.Group("reviews")
	reviews.GET("/", reviewHandler.HandleListReviews)
	reviews.GET("/:id", reviewHandler.HandleGetReviewById)

	ai := r.Group("ai")

	mcpHandler := handlers.NewMcpHandler(client)
	mcp := ai.Group("mcp")
	mcp.POST("/", mcpHandler.HandleAddMcpServer)
	mcp.GET("/", mcpHandler.HandleListMcpServers)

	aiModelHandler := handlers.NewAIModelHandler(client)
	aiModels := ai.Group("models")
	aiModels.POST("/", aiModelHandler.HandleAddAIModel)
	aiModels.GET("/", aiModelHandler.HandleListAIModels)

	log.Fatal(r.Run())
}
