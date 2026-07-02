package main

import (
	"context"
	"log"
	"modlet/cmd/api/handlers"
	"modlet/ent"

	scalar "github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// @title Modlet API Reference
// @version 0.0.0-alfa
// @BasePath /
func main() {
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

	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")
	if err != nil {
		log.Fatal("failed to connect to database: " + err.Error())
	}
	defer client.Close()

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatal("failed to create schema resources: " + err.Error())
	}

	reportHandler := handlers.NewReportHandler(client)

	reports := r.Group("reports")
	reports.POST("/", reportHandler.HandleRegisterReport)
	reports.GET("/:id", reportHandler.HandleGetRegisterById)

	ai := r.Group("ai")

	mcpHandler := handlers.NewMcpHandler(client)
	mcp := ai.Group("mcp")
	mcp.POST("/", mcpHandler.HandleAddMcpServer)
	mcp.GET("/", mcpHandler.HandleListMcpServers)

	aiModelHandler := handlers.NewAIModelHandler(client)
	aiModels := ai.Group("models")
	aiModels.POST("/", aiModelHandler.HandleAddAIModel)

	log.Fatal(r.Run())
}
