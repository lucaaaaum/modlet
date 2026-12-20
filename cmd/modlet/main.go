package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"modlet/cmd/modlet/handlers"
	"modlet/cmd/modlet/workers"
	_ "modlet/ent/runtime"
	"modlet/internal/application/access"
	"modlet/internal/application/retention"
	"modlet/internal/application/system"
	"modlet/internal/application/uow"
	"modlet/internal/infrastructure/config"
	"modlet/internal/infrastructure/database"
	"modlet/internal/infrastructure/encryption"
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
	var err error
	if len(os.Args) > 1 {
		err = runCommand(context.Background(), os.Args[1:], os.Getenv, os.ReadFile, os.Stdout)
	} else {
		err = run(context.Background(), os.Getenv, os.ReadFile)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// run serves the API and runs the job queue until ctx ends or the process
// receives SIGINT or SIGTERM, then lets open requests and running moderations
// finish.
func run(ctx context.Context, getenv func(string) string, readFile func(string) ([]byte, error)) error {
	cfg, err := config.Load(getenv, readFile)
	if err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}
	if cfg.EncryptionKey == nil {
		return errors.New("MODLET_ENCRYPTION_KEY (or encryption.key in modlet.toml) is required: set it to 32 random bytes in base64, such as the output of openssl rand -base64 32")
	}
	cipher, err := encryption.NewCipher(cfg.EncryptionKey)
	if err != nil {
		return fmt.Errorf("failed to build the cipher: %w", err)
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to the database: %w", err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		return fmt.Errorf("failed to migrate the database: %w", err)
	}

	unitOfWorkManager := uow.NewManager(db)

	jobInserter, err := river.NewClient(riverdatabasesql.New(db), &river.Config{Logger: slog.New(log.Default())})
	if err != nil {
		return fmt.Errorf("failed to create the river job inserter: %w", err)
	}
	riverClient, dbPool, err := startRiver(ctx, unitOfWorkManager, jobInserter, cipher, cfg)
	if err != nil {
		return err
	}
	defer dbPool.Close()

	mux := http.NewServeMux()
	mapPingPong(mux)

	humaConfig := huma.DefaultConfig("Modlet API Reference", buildVersion())
	humaConfig.DocsRenderer = huma.DocsRendererScalar
	handlers.DeclareTokenSecurity(&humaConfig)
	api := humago.New(mux, humaConfig)
	tokenUsage := access.NewTokenUsage()
	api.UseMiddleware(logRequest, handlers.RequireToken(api, handlers.TokenAuthenticator(unitOfWorkManager, tokenUsage)))

	mapEndpoints(api, unitOfWorkManager, jobInserter, cipher, cfg)

	usageContext, stopUsage := context.WithCancel(context.Background())
	go flushTokenUsageRegularly(usageContext, tokenUsage, unitOfWorkManager)

	server := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: mux}
	serverErr := make(chan error, 1)
	go func() {
		log.Info("starting the server", "addr", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	signals, stopSignals := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	select {
	case err = <-serverErr:
		err = fmt.Errorf("failed to serve: %w", err)
	case <-signals.Done():
	}
	// A second signal kills the process at once, for when waiting isn't wanted.
	stopSignals()
	shutdown(server, riverClient, cfg.JobGracePeriod)
	stopUsage()
	flushTokenUsage(tokenUsage, unitOfWorkManager)
	return err
}

// tokenUsageInterval is how stale a token's last use may be: writing it on
// every request would turn every read into a write.
const tokenUsageInterval = time.Minute

func flushTokenUsageRegularly(ctx context.Context, usage *access.TokenUsage, manager *uow.Manager) {
	ticker := time.NewTicker(tokenUsageInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			flushTokenUsage(usage, manager)
		}
	}
}

// flushTokenUsage only logs a failure: the uses stay gathered for the next
// flush.
func flushTokenUsage(usage *access.TokenUsage, manager *uow.Manager) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := usage.Flush(ctx, manager); err != nil {
		log.Error("failed to record the tokens' last use", "error", err)
	}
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

// startRiver migrates River's tables and starts the working client on a pgx
// pool of its own, which the caller closes once the client has stopped.
func startRiver(ctx context.Context, unitOfWorkManager *uow.Manager, jobInserter workers.JobInserter, cipher *encryption.Cipher, cfg config.Config) (*river.Client[pgx.Tx], *pgxpool.Pool, error) {
	riverWorkers := river.NewWorkers()
	river.AddWorker(riverWorkers, workers.NewModerationWorker(unitOfWorkManager, fantasymoderator.NewFantasyModerator(buildVersion()), jobInserter, cipher))
	river.AddWorker(riverWorkers, workers.NewModerationSweepWorker(unitOfWorkManager, jobInserter))
	river.AddWorker(riverWorkers, workers.NewWebhookDeliveryWorker(unitOfWorkManager))
	river.AddWorker(riverWorkers, workers.NewReportRetentionWorker(unitOfWorkManager, configuredSettings(cfg)))

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create the database pool: %w", err)
	}
	riverClient, err := migrateAndStartRiver(ctx, dbPool, riverWorkers, cfg)
	if err != nil {
		dbPool.Close()
		return nil, nil, err
	}
	return riverClient, dbPool, nil
}

func migrateAndStartRiver(ctx context.Context, dbPool *pgxpool.Pool, riverWorkers *river.Workers, cfg config.Config) (*river.Client[pgx.Tx], error) {
	migrator, err := rivermigrate.New(riverpgxv5.New(dbPool), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create the river migrator: %w", err)
	}
	res, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to migrate river: %w", err)
	}
	log.Info("migrated river to versions", "versions", res.Versions)

	if err := workers.IndexModerationJobs(ctx, dbPool); err != nil {
		return nil, fmt.Errorf("failed to index the moderation jobs: %w", err)
	}

	riverClient, err := river.NewClient(riverpgxv5.New(dbPool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault:     {MaxWorkers: 10},
			workers.SweepQueue:     {MaxWorkers: 1},
			workers.WebhookQueue:   {MaxWorkers: 10},
			workers.RetentionQueue: {MaxWorkers: 1},
		},
		PeriodicJobs: []*river.PeriodicJob{
			river.NewPeriodicJob(river.PeriodicInterval(cfg.SweepInterval), func() (river.JobArgs, *river.InsertOpts) {
				return workers.ModerationSweepArgs{}, nil
			}, &river.PeriodicJobOpts{RunOnStart: true}),
			river.NewPeriodicJob(river.PeriodicInterval(workers.RetentionInterval), func() (river.JobArgs, *river.InsertOpts) {
				return workers.ReportRetentionArgs{}, nil
			}, &river.PeriodicJobOpts{RunOnStart: true}),
		},
		Workers:         riverWorkers,
		JobTimeout:      10 * time.Minute,
		SoftStopTimeout: cfg.JobGracePeriod,
		Logger:          slog.New(log.Default()),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create the river client: %w", err)
	}
	// Started on a context of its own, since River stops its work when that
	// context ends, before shutdown can give moderations their grace period.
	if err := riverClient.Start(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to start the river client: %w", err)
	}
	return riverClient, nil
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

func mapEndpoints(api huma.API, unitOfWorkManager *uow.Manager, jobInserter *river.Client[*sql.Tx], cipher *encryption.Cipher, cfg config.Config) {
	configured := configuredSettings(cfg)
	handlers.NewReportHandler(unitOfWorkManager, jobInserter, configured).MapEndpoints(api)
	handlers.NewSystemHandler(unitOfWorkManager, configured).MapEndpoints(api)
	handlers.NewReviewHandler(unitOfWorkManager).MapEndpoints(api)

	ai := huma.NewGroup(api, "/ai")
	handlers.NewMcpHandler(unitOfWorkManager).MapEndpoints(ai)
	handlers.NewProviderHandler(unitOfWorkManager, cipher).MapEndpoints(ai)
	handlers.NewProfileHandler(unitOfWorkManager).MapEndpoints(ai)

	handlers.NewTokenHandler(unitOfWorkManager).MapEndpoints(api)
	handlers.NewGroupHandler(unitOfWorkManager).MapEndpoints(api)
	handlers.NewWebhookHandler(unitOfWorkManager).MapEndpoints(api)
}

func configuredSettings(cfg config.Config) system.Configured {
	locked := map[system.Key]bool{}
	for _, key := range system.Keys {
		locked[key] = cfg.Given[string(key)]
	}
	return system.Configured{
		Settings: system.Settings{
			DefaultSystemPrompt:  cfg.DefaultSystemPrompt,
			PromptInjectionGuard: cfg.PromptInjectionGuard,
			Retention: retention.Periods{
				Positive:     cfg.RetentionPositiveDays,
				Negative:     cfg.RetentionNegativeDays,
				Inconclusive: cfg.RetentionInconclusiveDays,
				Unreviewed:   cfg.RetentionUnreviewedDays,
			},
		},
		Locked: locked,
	}
}
