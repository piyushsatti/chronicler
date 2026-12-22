package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/piyushsatti/chronicler/apps/api/internal/agent"
	"github.com/piyushsatti/chronicler/apps/api/internal/app"
	"github.com/piyushsatti/chronicler/apps/api/internal/graph"
	"github.com/piyushsatti/chronicler/apps/api/internal/ingest"
	"github.com/piyushsatti/chronicler/apps/api/internal/login"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/httpserver"
	"gopkg.in/yaml.v3"
)

// HTTP methods we care about on the public surface.
var httpMethods = []string{"get", "post", "put", "patch", "delete"}

// muxOnlyAllowlist: /v1 routes mounted without an openapi.yaml entry. Product
// reads and commands go through GraphQL, so a new REST route fails this test.
var muxOnlyAllowlist = map[string]struct{}{
	"POST /v1/graphql": {}, // described in openapi info; not a REST path entry
}

func TestOpenAPIMatchesMux(t *testing.T) {
	openapiOps := loadOpenAPIOperations(t)
	muxOps := mountMuxOperations(t)

	openapiSet := map[string]struct{}{}
	for _, op := range openapiOps {
		openapiSet[op] = struct{}{}
	}
	muxSet := map[string]struct{}{}
	for _, op := range muxOps {
		muxSet[op] = struct{}{}
	}

	var missingOnMux []string
	for _, op := range openapiOps {
		if _, ok := muxSet[op]; !ok {
			missingOnMux = append(missingOnMux, op)
		}
	}
	if len(missingOnMux) > 0 {
		t.Fatalf("OpenAPI operations missing on mux:\n  %s", strings.Join(missingOnMux, "\n  "))
	}

	var missingInOpenAPI []string
	for _, op := range muxOps {
		if !strings.Contains(op, " /v1/") && !strings.HasSuffix(op, " /v1") {
			// Unversioned routes (/health, /auth/*) need not be in OpenAPI for the reverse check,
			// but they currently are — only enforce /v1 → OpenAPI.
			continue
		}
		if _, ok := openapiSet[op]; ok {
			continue
		}
		if _, ok := muxOnlyAllowlist[op]; ok {
			continue
		}
		missingInOpenAPI = append(missingInOpenAPI, op)
	}
	if len(missingInOpenAPI) > 0 {
		t.Fatalf("mux /v1 routes missing from OpenAPI (add to openapi.yaml or muxOnlyAllowlist):\n  %s",
			strings.Join(missingInOpenAPI, "\n  "))
	}
}

func TestMuxOnlyAllowlistStillRegistered(t *testing.T) {
	muxSet := map[string]struct{}{}
	for _, op := range mountMuxOperations(t) {
		muxSet[op] = struct{}{}
	}
	for op := range muxOnlyAllowlist {
		if _, ok := muxSet[op]; !ok {
			t.Errorf("allowlisted op %q not registered on mux — remove from muxOnlyAllowlist", op)
		}
	}
}

// The eight product reads that used to have REST twins keep their GraphQL
// query and their row in the routing record, and no longer mount a route.
func TestRemovedProductRoutesKeepGraphQLDestination(t *testing.T) {
	routing, err := os.ReadFile(filepath.Join(contractsDir(t), "field-routing.md"))
	if err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile(filepath.Join(contractsDir(t), "schema.graphql"))
	if err != nil {
		t.Fatal(err)
	}
	mounted := map[string]bool{}
	for _, op := range mountMuxOperations(t) {
		mounted[op] = true
	}
	for route, query := range map[string]string{
		"GET /v1/documents/{id}/revisions":      "documentRevisions",
		"GET /v1/documents/trash":               "documentsTrash",
		"GET /v1/me/notifications/unread-count": "myUnreadNotificationCount",
		"GET /v1/members/me":                    "memberMe",
		"GET /v1/search/kinds":                  "searchableKinds",
		"GET /v1/stats":                         "siteStats",
		"GET /v1/time/game-date":                "gameDate",
		"GET /v1/time/real-dates":               "realDates",
	} {
		if mounted[route] {
			t.Errorf("%s is mounted again", route)
		}
		if !regexp.MustCompile(`(?m)^  ` + query + `[(:]`).Match(schema) {
			t.Errorf("GraphQL query %s missing", query)
		}
		if !regexp.MustCompile("(?m)^.*`" + regexp.QuoteMeta(route) + "`.*Query\\." + query + `\b`).Match(routing) {
			t.Errorf("field-routing.md lost %s -> %s", route, query)
		}
	}
}

func mountMuxOperations(t *testing.T) []string {
	t.Helper()
	mux := httpserver.NewRecordingMux()
	app.Mount(mux, app.HTTPDeps{
		Resolver: &graph.Resolver{},
		Login: login.New(login.Config{
			ClientID:     "test",
			ClientSecret: "dev",
			RedirectURI:  "http://localhost/auth/discord/callback",
			JWTSecret:    "test-secret",
		}, login.StaticMemberStore{}),
		Ingest: ingest.New("test-ingest", &ingest.MemoryStore{}),
		Agent:  agent.New("test-ingest", "test-worker", nil, false),
	})
	out := append([]string(nil), mux.Patterns...)
	sort.Strings(out)
	return out
}

func loadOpenAPIOperations(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(contractsDir(t), "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var ops []string
	for path, methods := range doc.Paths {
		for _, m := range httpMethods {
			if _, ok := methods[m]; ok {
				ops = append(ops, strings.ToUpper(m)+" "+path)
			}
		}
	}
	sort.Strings(ops)
	if len(ops) == 0 {
		t.Fatal("openapi.yaml produced zero operations")
	}
	return ops
}
