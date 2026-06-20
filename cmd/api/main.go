package main

import (
	"log"
	"modlet/cmd/api/requests/moderation"
	"modlet/internal/domain/moderation/report"
	"modlet/internal/infrastructure"

	scalar "github.com/MarceloPetrucio/go-scalar-api-reference"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func main() {
	r := gin.Default()

	r.StaticFile("/openapi.json", "./openapi.json")
	r.GET("/scalar", func(ctx *gin.Context) {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: "/openapi.json",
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

	reports.POST("/", func(ctx *gin.Context) {
		var request moderation.RegisterReportCommand
		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.JSON(400, gin.H{"error": "invalid request: " + err.Error()})
			return
		}

		report, err := report.NewReport(request.SourceId, request.SourceRef, request.Payload)
		if err != nil {
			ctx.JSON(400, gin.H{"error": "failed to create report: " + err.Error()})
			return
		}

		err = reportRepository.AddReport(ctx, report)
		if err != nil {
			ctx.JSON(500, gin.H{"error": "failed to create report: " + err.Error()})
			return
		}

		ctx.JSON(201, report)
	})

	reports.GET("/:id", func(ctx *gin.Context) {
		idString := ctx.Param("id")
		parsedId, err := uuid.Parse(idString)
		if err != nil {
			ctx.JSON(400, gin.H{"error": "invalid report ID"})
			return
		}
		report, err := reportRepository.GetReportById(ctx, parsedId)
		if err != nil {
			ctx.JSON(500, gin.H{"error": "failed to retrieve report: " + err.Error()})
			return
		}

		if report == nil {
			ctx.JSON(404, gin.H{"error": "report not found"})
			return
		}

		ctx.JSON(200, report)
	})

	log.Fatal(r.Run())
}
