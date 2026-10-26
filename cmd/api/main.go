package main

import (
	"context"
	"database/sql"
	"log/slog"
	"modlet/cmd/api/handlers"
	"modlet/cmd/api/workers"
	"modlet/ent"
	"modlet/ent/provider"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"modlet/internal/infrastructure/config"
	"net/http"
	"time"

	"charm.land/log/v2"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

func main() {
	cfg := config.Load()

	entClient, err := openEntClient(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database: " + err.Error())
	}
	defer entClient.Close()
	if err := entClient.Schema.Create(context.Background()); err != nil {
		log.Fatal("failed to create schema resources: " + err.Error())
	}

	unitOfWorkManager := uow.NewManager(entClient)
	seedOpenAIProvider(unitOfWorkManager, cfg)

	riverClient := buildRiverClient(unitOfWorkManager, cfg)
	defer riverClient.Stop(context.Background())

	mux := http.NewServeMux()
	mapPingPong(mux)

	humaConfig := huma.DefaultConfig("Modlet API Reference", "0.0.0-alfa")
	humaConfig.DocsRenderer = huma.DocsRendererScalar
	api := humago.New(mux, humaConfig)
	api.UseMiddleware(logRequest)

	mapEndpoints(api, unitOfWorkManager, riverClient)

	log.Info("starting the server", "addr", ":8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// openEntClient pins the session time zone to UTC whatever the DSN or the
// server say, because lib/pq returns timestamps in the session's time zone
// and the API promises UTC.
func openEntClient(databaseURL string) (*ent.Client, error) {
	pqConfig, err := pq.NewConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	if pqConfig.Runtime == nil {
		pqConfig.Runtime = map[string]string{}
	}
	pqConfig.Runtime["timezone"] = "UTC"

	connector, err := pq.NewConnectorConfig(pqConfig)
	if err != nil {
		return nil, err
	}
	driver := entsql.OpenDB(dialect.Postgres, sql.OpenDB(connector))
	return ent.NewClient(ent.Driver(driver)), nil
}

// seedOpenAIProvider keeps OPENAI_API_KEY working as a way to configure the
// openai provider, without overriding a key rotated through the API since.
func seedOpenAIProvider(unitOfWorkManager *uow.Manager, cfg config.Config) {
	if cfg.OpenAIAPIKey == "" {
		return
	}
	err := unitOfWorkManager.Write(context.Background(), func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		exists, err := client.Provider.Query().Where(provider.Name(string(ai.ProviderKindOpenAI))).Exist(ctx)
		if err != nil || exists {
			return err
		}
		_, err = client.Provider.Create().
			SetName(string(ai.ProviderKindOpenAI)).
			SetKind(ai.ProviderKindOpenAI).
			SetDescription("Seeded from OPENAI_API_KEY").
			SetAPIKey(cfg.OpenAIAPIKey).
			Save(ctx)
		return err
	})
	if err != nil {
		log.Fatal("failed to seed the openai provider: " + err.Error())
	}
}

func buildRiverClient(unitOfWorkManager *uow.Manager, cfg config.Config) *river.Client[pgx.Tx] {
	riverWorkers := river.NewWorkers()
	if err := river.AddWorkerSafely(riverWorkers, workers.NewModerationWorker(unitOfWorkManager)); err != nil {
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

func mapPingPong(mux *http.ServeMux) {
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})
}

func logRequest(ctx huma.Context, next func(huma.Context)) {
	start := time.Now()
	url := ctx.URL()

	next(ctx)

	log.Info("http request",
		"status", ctx.Status(),
		"method", ctx.Method(),
		"path", url.RequestURI(),
		"latency", time.Since(start),
		"client_ip", ctx.RemoteAddr(),
	)
}

func mapEndpoints(api huma.API, unitOfWorkManager *uow.Manager, riverClient *river.Client[pgx.Tx]) {
	handlers.NewReportHandler(unitOfWorkManager, riverClient).MapEndpoints(api)
	handlers.NewReviewHandler(unitOfWorkManager).MapEndpoints(api)

	ai := huma.NewGroup(api, "/ai")
	handlers.NewMcpHandler(unitOfWorkManager).MapEndpoints(ai)
	handlers.NewProviderHandler(unitOfWorkManager).MapEndpoints(ai)
	handlers.NewProfileHandler(unitOfWorkManager).MapEndpoints(ai)
}
