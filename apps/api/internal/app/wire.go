package app

import (
	"context"
	"log/slog"

	"github.com/piyushsatti/chronicler/apps/api/internal/agent"
	"github.com/piyushsatti/chronicler/apps/api/internal/character"
	"github.com/piyushsatti/chronicler/apps/api/internal/delivery"
	"github.com/piyushsatti/chronicler/apps/api/internal/graph"
	"github.com/piyushsatti/chronicler/apps/api/internal/ingest"
	"github.com/piyushsatti/chronicler/apps/api/internal/member"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/auth"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/config"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/db"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/jobs"
)

type WireOption func(*wireOptions)

type wireOptions struct {
	ddbClient character.DdbClient
}

func WithDdbClient(client character.DdbClient) WireOption {
	return func(o *wireOptions) { o.ddbClient = client }
}

type API struct {
	Authority auth.AuthorityResolver
	Pool      *db.Pool
	Resolver  *graph.Resolver
	Ingest    ingest.Store
	Agent     *agent.Service
	JobStore  jobs.Store
	Members   *member.PostgresStore
}

func Wire(ctx context.Context, cfg config.Config, opts ...WireOption) API {
	var options wireOptions
	for _, opt := range opts {
		opt(&options)
	}
	mem := API{
		Ingest:   &ingest.MemoryStore{},
		Agent:    agent.New(cfg.IngestSecret, cfg.AgentWorkerSecret, nil, cfg.Agent.InlineComplete),
		JobStore: &delivery.MemoryStore{},
	}
	mem.Resolver = &graph.Resolver{}

	pool, err := db.Connect(ctx, cfg.DatabaseURL, db.ConnectOptions(string(cfg.Env))...)
	if err != nil {
		if cfg.RequireDatabase {
			slog.Error("database required but unavailable", "env", cfg.Env, "error", err)
			panic("database required: " + err.Error())
		}
		if _, err := cfg.Validate(ctx, nil, nil); err != nil {
			slog.Error("startup configuration invalid", "error", err)
			panic("startup configuration: " + err.Error())
		}
		slog.Warn("database unavailable; using in-memory stores", "error", err)
		return mem
	}
	return wirePostgres(ctx, cfg, pool, mem, options.ddbClient)
}

func wirePostgres(ctx context.Context, cfg config.Config, pool *db.Pool, base API, ddbClient character.DdbClient) API {
	pgxPool := pool.Pool
	jobStore := jobs.NewPostgresStore(pgxPool)

	ownerLookup, err := member.NewFromDBTX(pgxPool, "")
	var ownerID string
	if err == nil {
		ownerID, err = cfg.Validate(ctx, ownerLookup.ResolveAuthority, func(ctx context.Context, discordID string) (string, error) {
			found, err := ownerLookup.GetByDiscordID(ctx, discordID)
			return found.ID, err
		})
	}
	var memStore *member.PostgresStore
	if err == nil {
		memStore, err = member.NewFromDBTX(pgxPool, ownerID)
	}
	if err != nil {
		pool.Close()
		slog.Error("member authority wiring failed", "error", err)
		panic("member authority wiring: " + err.Error())
	}
	base.Authority = memStore.ResolveAuthority

	services, err := wireProductServices(pgxPool, pool, memStore, []byte(cfg.JWTSecret), graph.Services{}, ddbClient)
	if err != nil {
		slog.Error("product GraphQL wiring failed", "error", err)
		panic("product GraphQL wiring: " + err.Error())
	}
	resolver, err := graph.NewResolver(services)
	if err != nil {
		slog.Error("GraphQL resolver construction failed", "error", err)
		panic("GraphQL resolver: " + err.Error())
	}

	base.Pool = pool
	base.Resolver = resolver
	base.Ingest = ingest.NewPostgresStore(pgxPool)
	base.Agent = agent.New(cfg.IngestSecret, cfg.AgentWorkerSecret, agent.NewPostgresStore(pgxPool), cfg.Agent.InlineComplete)
	base.JobStore = jobStore
	base.Members = memStore
	return base
}
