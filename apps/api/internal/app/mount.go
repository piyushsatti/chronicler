package app

import (
	"net/http"

	"github.com/piyushsatti/chronicler/apps/api/internal/agent"
	"github.com/piyushsatti/chronicler/apps/api/internal/graph"
	"github.com/piyushsatti/chronicler/apps/api/internal/ingest"
	"github.com/piyushsatti/chronicler/apps/api/internal/login"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/auth"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/config"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/graphql"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/httpserver"
)

// HTTPDeps are the collaborators Mount needs. Product reads and commands go
// through GraphQL; the other routes are auth, ingest and agent protocols.
type HTTPDeps struct {
	Resolver      *graph.Resolver
	Authority     auth.AuthorityResolver
	Login         *login.Service
	Ingest        *ingest.Handler
	Agent         *agent.Service
	Introspection bool
}

// Mount registers the HTTP surface used by cmd/api (health, auth, GraphQL, ingest, agent).
func Mount(mux httpserver.Router, d HTTPDeps) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	limits := graphql.DefaultLimits()
	limits.Introspection = d.Introspection
	mux.Handle("POST /v1/graphql", graphql.NewHandler(d.Resolver, limits, d.Authority))

	if d.Login != nil {
		d.Login.Routes(mux)
	}
	if d.Ingest != nil {
		d.Ingest.Routes(mux)
	}
	if d.Agent != nil {
		d.Agent.Routes(mux)
	}
}

// MountFromAPI builds HTTPDeps from a Wire'd API and env config, then Mounts.
func MountFromAPI(mux httpserver.Router, runtime API, cfg config.Config) {
	var memberStore login.MemberStore = login.StaticMemberStore{}
	if runtime.Members != nil {
		memberStore = runtime.Members
	}

	Mount(mux, HTTPDeps{
		Resolver:  runtime.Resolver,
		Authority: runtime.Authority,
		Login: login.New(login.Config{
			ClientID:      cfg.DiscordClientID,
			ClientSecret:  cfg.DiscordSecret,
			RedirectURI:   cfg.DiscordRedirect,
			JWTSecret:     cfg.JWTSecret,
			AllowDevLogin: cfg.Env != config.EnvProduction,
		}, memberStore),
		Ingest:        ingest.New(cfg.IngestSecret, runtime.Ingest),
		Agent:         runtime.Agent,
		Introspection: cfg.Env != config.EnvProduction,
	})
}
