package main

import (
	"log"
	"modlet/cmd/api/handlers"
	"modlet/internal/infrastructure"

	scalar "github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gin-gonic/gin"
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

	reports := r.Group("reports")

	db, err := infrastructure.NewSqliteDatabase("reports.db")
	if err != nil {
		log.Fatal("failed to initialize database: " + err.Error())
	}

	reportRepository := infrastructure.NewReportRepo(db)

	reportHandler := handlers.NewReportHandler(reportRepository)

	reports.POST("/", reportHandler.HandleRegisterReport)

	reports.GET("/:id", reportHandler.HandleGetRegisterById)

	log.Fatal(r.Run())
}
