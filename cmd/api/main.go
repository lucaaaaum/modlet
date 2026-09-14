package main

import (
	"context"
	"log/slog"
	"modlet/cmd/api/handlers"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/internal/infrastructure/config"
	"strings"
	"time"

	"charm.land/log/v2"
	scalar "github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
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

	gin.DefaultWriter = ginDebugWriter{}
	gin.DefaultErrorWriter = ginErrorWriter{}

	r := gin.New()
	r.Use(ginLogger(), gin.RecoveryWithWriter(ginErrorWriter{}))

	mapStaticFiles(r)
	mapScalar(r)
	mapPingPong(r)

	entClient, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database: " + err.Error())
	}
	defer entClient.Close()
	if err := entClient.Schema.Create(context.Background()); err != nil {
		log.Fatal("failed to create schema resources: " + err.Error())
	}

	riverClient := buildRiverClient(entClient, cfg)
	defer riverClient.Stop(context.Background())

	mapReportEndpoints(entClient, riverClient, r)
	mapReviewEndpoints(entClient, r)
	mapAIEndpoints(r, entClient)

	log.Fatal(r.Run())
}

type ginDebugWriter struct{}

func (ginDebugWriter) Write(p []byte) (int, error) {
	msg := strings.TrimSpace(strings.TrimPrefix(string(p), "[GIN-debug] "))
	switch {
	case strings.Contains(msg, "[WARNING]"):
		log.Warn(strings.TrimSpace(strings.Replace(msg, "[WARNING]", "", 1)))
	case msg != "":
		log.Debug(msg)
	}
	return len(p), nil
}

type ginErrorWriter struct{}

func (ginErrorWriter) Write(p []byte) (int, error) {
	if msg := strings.TrimSpace(string(p)); msg != "" {
		log.Error(msg)
	}
	return len(p), nil
}

func ginLogger() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.Request.URL.Path
		if raw := ctx.Request.URL.RawQuery; raw != "" {
			path += "?" + raw
		}

		ctx.Next()

		log.Info("http request",
			"status", ctx.Writer.Status(),
			"method", ctx.Request.Method,
			"path", path,
			"latency", time.Since(start),
			"client_ip", ctx.ClientIP(),
			"errors", ctx.Errors.String(),
		)
	}
}

func mapStaticFiles(r *gin.Engine) {
	r.StaticFile("/openapi.json", "./docs/swagger.json")
}

func mapScalar(r *gin.Engine) {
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
}

func mapPingPong(r *gin.Engine) {
	r.GET("ping", func(ctx *gin.Context) {
		ctx.String(200, "pong")
	})
}

func buildRiverClient(entClient *ent.Client, cfg config.Config) *river.Client[pgx.Tx] {
	riverWorkers := river.NewWorkers()
	if err := river.AddWorkerSafely(riverWorkers, workers.NewModerationWorker(entClient, cfg)); err != nil {
		log.Fatal("failed to add moderation worker: " + err.Error())
	}

	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool: " + err.Error())
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(dbPool), nil)
	if err != nil {
		log.Fatal("failed to create river migrator: " + err.Error())
	}

	res, err := migrator.Migrate(context.Background(), rivermigrate.DirectionUp, nil)
	if err != nil {
		log.Fatal("failed to migrate river: " + err.Error())
	}

	log.Info("migrated river to versions", "versions", res.Versions)

	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		},
		Workers:    riverWorkers,
		JobTimeout: 10 * time.Minute,
		Logger:     slog.New(log.Default()),
	})

	if err != nil {
		log.Fatal("failed to create river client: " + err.Error())
	}

	if err := riverClient.Start(context.Background()); err != nil {
		log.Fatal("failed to start river client: " + err.Error())
	}
	return riverClient
}

func mapReportEndpoints(entClient *ent.Client, riverClient *river.Client[pgx.Tx], r *gin.Engine) {
	reportHandler := handlers.NewReportHandler(entClient, riverClient)
	reports := r.Group("reports")
	reports.POST("/", reportHandler.HandleRegisterReport)
	reports.GET("/:id", reportHandler.HandleGetRegisterById)
}

func mapReviewEndpoints(entClient *ent.Client, r *gin.Engine) {
	reviewHandler := handlers.NewReviewHandler(entClient)
	reviews := r.Group("reviews")
	reviews.GET("/", reviewHandler.HandleListReviews)
	reviews.GET("/:id", reviewHandler.HandleGetReviewById)
}

func mapAIEndpoints(r *gin.Engine, entClient *ent.Client) {
	ai := r.Group("ai")

	mcpHandler := handlers.NewMcpHandler(entClient)
	mcp := ai.Group("mcp")
	mcp.POST("/", mcpHandler.HandleAddMcpServer)
	mcp.GET("/", mcpHandler.HandleListMcpServers)

	aiModelHandler := handlers.NewAIModelHandler(entClient)
	aiModels := ai.Group("models")
	aiModels.POST("/", aiModelHandler.HandleAddAIModel)
	aiModels.GET("/", aiModelHandler.HandleListAIModels)
}
