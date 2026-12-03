package main

import (
	"context"
	"database/sql"
	"log/slog"
	"modlet/cmd/api/handlers"
	"modlet/cmd/api/workers"
	"modlet/ent/provider"
	_ "modlet/ent/runtime"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"modlet/internal/infrastructure/config"
	"modlet/internal/infrastructure/database"
	fantasymoderator "modlet/internal/infrastructure/fantasy"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"charm.land/log/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

func main() {
	if len(os.Args) > 1 {
		if err := runCommand(os.Args[1:]); err != nil {
			log.Fatal("command failed", "error", err)
		}
		return
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load the configuration", "error", err)
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database", "error", err)
	}
	if err := database.Migrate(context.Background(), db); err != nil {
		log.Fatal("failed to migrate the database", "error", err)
	}

	unitOfWorkManager := uow.NewManager(db)
	seedOpenAIProvider(unitOfWorkManager, cfg)

	jobInserter := buildJobInserter(db)
	riverClient := buildRiverClient(unitOfWorkManager, jobInserter, cfg)

	mux := http.NewServeMux()
	mapPingPong(mux)

	humaConfig := huma.DefaultConfig("Modlet API Reference", "0.0.0-alfa")
	humaConfig.DocsRenderer = huma.DocsRendererScalar
	handlers.DeclareTokenSecurity(&humaConfig)
	api := humago.New(mux, humaConfig)
	api.UseMiddleware(logRequest, handlers.RequireToken(api, handlers.TokenAuthenticator(unitOfWorkManager)))

	mapEndpoints(api, unitOfWorkManager, jobInserter, cfg)

	server := &http.Server{Addr: ":8080", Handler: mux}
	serverErr := make(chan error, 1)
	go func() {
		log.Info("starting the server", "addr", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	signals, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	select {
	case err := <-serverErr:
		log.Fatal("failed to serve", "error", err)
	case <-signals.Done():
	}
	// A second signal kills the process at once, for when waiting isn't wanted.
	stopSignals()
	shutdown(server, riverClient, cfg.JobGracePeriod)
}

// shutdown lets in-flight requests and moderations finish, so a restart doesn't
// cut a moderation short and pay for its LLM calls again when River retries it.
func shutdown(server *http.Server, riverClient *river.Client[pgx.Tx], jobGracePeriod time.Duration) {
	log.Info("shutting down", "grace_period", jobGracePeriod)
	ctx, cancel := context.WithTimeout(context.Background(), jobGracePeriod+15*time.Second)
	defer cancel()

	var stopping sync.WaitGroup
	stopping.Go(func() {
		if err := server.Shutdown(ctx); err != nil {
			log.Error("failed to shut the server down", "error", err)
		}
	})
	stopping.Go(func() {
		if err := riverClient.Stop(ctx); err != nil {
			log.Error("failed to stop river", "error", err)
		}
	})
	stopping.Wait()
	log.Info("shut down")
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
		log.Fatal("failed to seed the openai provider", "error", err)
	}
}

func buildRiverClient(unitOfWorkManager *uow.Manager, jobInserter workers.JobInserter, cfg config.Config) *river.Client[pgx.Tx] {
	riverWorkers := river.NewWorkers()
	if err := river.AddWorkerSafely(riverWorkers, workers.NewModerationWorker(unitOfWorkManager, fantasymoderator.NewFantasyModerator(), jobInserter)); err != nil {
		log.Fatal("failed to add moderation worker", "error", err)
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewModerationSweepWorker(unitOfWorkManager, jobInserter)); err != nil {
		log.Fatal("failed to add moderation sweep worker", "error", err)
	}
	if err := river.AddWorkerSafely(riverWorkers, workers.NewWebhookDeliveryWorker(unitOfWorkManager)); err != nil {
		log.Fatal("failed to add webhook delivery worker", "error", err)
	}

	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool", "error", err)
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(dbPool), nil)
	if err != nil {
		log.Fatal("failed to create river migrator", "error", err)
	}

	res, err := migrator.Migrate(context.Background(), rivermigrate.DirectionUp, nil)
	if err != nil {
		log.Fatal("failed to migrate river", "error", err)
	}

	log.Info("migrated river to versions", "versions", res.Versions)

	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault:   {MaxWorkers: 10},
			workers.SweepQueue:   {MaxWorkers: 1},
			workers.WebhookQueue: {MaxWorkers: 10},
		},
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(river.PeriodicInterval(time.Minute), func() (river.JobArgs, *river.InsertOpts) {
				return workers.ModerationSweepArgs{}, nil
			}, &river.PeriodicJobOpts{RunOnStart: true}),
		},
		Workers:         riverWorkers,
		JobTimeout:      10 * time.Minute,
		SoftStopTimeout: cfg.JobGracePeriod,
		Logger:          slog.New(log.Default()),
	})

	if err != nil {
		log.Fatal("failed to create river client", "error", err)
	}

	if err := riverClient.Start(context.Background()); err != nil {
		log.Fatal("failed to start river client", "error", err)
	}
	return riverClient
}

// buildJobInserter returns an insert-only River client on the database/sql
// pool the unit of work uses, since the working client's pgx transactions
// can't join the ones ent writes in.
func buildJobInserter(db *sql.DB) *river.Client[*sql.Tx] {
	jobInserter, err := river.NewClient(riverdatabasesql.New(db), &river.Config{
		Logger: slog.New(log.Default()),
	})
	if err != nil {
		log.Fatal("failed to create the river job inserter", "error", err)
	}
	return jobInserter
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

func mapEndpoints(api huma.API, unitOfWorkManager *uow.Manager, jobInserter *river.Client[*sql.Tx], cfg config.Config) {
	handlers.NewReportHandler(unitOfWorkManager, jobInserter, cfg.PromptInjectionGuard).MapEndpoints(api)
	handlers.NewReviewHandler(unitOfWorkManager).MapEndpoints(api)

	ai := huma.NewGroup(api, "/ai")
	handlers.NewMcpHandler(unitOfWorkManager).MapEndpoints(ai)
	handlers.NewProviderHandler(unitOfWorkManager).MapEndpoints(ai)
	handlers.NewProfileHandler(unitOfWorkManager).MapEndpoints(ai)

	handlers.NewTokenHandler(unitOfWorkManager).MapEndpoints(api)
	handlers.NewWebhookHandler(unitOfWorkManager).MapEndpoints(api)
}
