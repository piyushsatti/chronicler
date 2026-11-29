# agent

The Python service that answers questions. Allowlisted Discord mentions ask about public rules and codex; the Go API stores the job; this service claims it, answers from Archive evidence through an inference gateway, and posts the result. It also indexes the public Archive. Jobs are durable in the API. No message broker is used on this path.

## Owns

- The answer harness (`chronicler.agent`): admit a question, run the research loop, validate citations. The default is two research rounds, a cost control; a question over the context budget gets the split-the-question reply.
- The worker process (`chronicler-agent`): claim jobs from the API, run the harness, post the result.
- The Archive stack (`chronicler.archive`, `chronicler.qa`): index public documents into a vector store and serve search and read tools over MCP. The model's only tools are Archive search and read; it has no web, shell or filesystem tools.
- Its trust boundaries: the ingest secret gates worker calls to the API; an Archive MCP token gates tool calls to Archive; the worker holds no database credentials.

## Carries

No HLRs yet.

## Talks to

- [agent--api](/docs/interfaces/agent--api.md): claim, renew, retry and complete question jobs over ingest-secret REST, and the Archive's anonymous reads of the public record. Discord submits and polls the same jobs through [discord--api](/docs/interfaces/discord--api.md).

## Depends on

- The API ([api](/docs/systems/api/README.md)): job store (`internal/agent`) and anonymous GraphQL as the Archive's live corpus source.
- LiteLLM: chat and embeddings gateway (external).
- LanceDB: the Archive vector store.
- MCP: the protocol Archive serves its tools over.

## Where it lives in the code

`apps/agent`, Python 3.12 with uv. From the repo root after `scripts/setup`: `uv run --directory apps/agent pytest`; the worker runs as `uv run --directory apps/agent chronicler-agent` and needs the environment in [environment](/docs/systems/agent/environment.md).

## Diagrams

The agent's containers (`deploy/compose/agent-archive.yml`) and what they call.

```mermaid
C4Container
  title agent
  System_Ext(discord, "discord", "chronicler bot")
  Container(api, "api", "Go", "Question jobs at /v1/agent/questions; public GraphQL at /v1/graphql")
  System_Boundary(agentsys, "agent") {
    Container(worker, "agent", "Python", "chronicler.agent worker: claims, answers, completes question jobs")
    Container(archive, "archive", "Python, MCP", "chronicler.archive: search_documents and read_document at /mcp")
    ContainerDb(index, "Archive index", "LanceDB", "Local folder at LANCEDB_PATH")
  }
  ContainerDb(pg, "API PostgreSQL", "PostgreSQL", "View public.archive_documents_v1")
  System_Ext(litellm, "LiteLLM", "Model gateway")
  Rel(discord, api, "POST question, poll GET")
  Rel(worker, api, "claim, renew, retry, complete")
  Rel(worker, archive, "MCP search and read")
  Rel(worker, litellm, "chat")
  Rel(archive, litellm, "embed, optional rerank")
  Rel(archive, api, "anonymous GraphQL")
  Rel(archive, index, "Vector and full-text search")
  Rel(archive, pg, "Reads candidate document ids, ARCHIVE_DATABASE_URL")
```

One mention question, from Discord to the reply. Questions that admission routes to a fixed answer skip the Archive and LiteLLM.

```mermaid
sequenceDiagram
  participant Bot as discord bot
  participant API as api
  participant Worker as agent worker
  participant Archive as archive (MCP)
  participant LLM as LiteLLM
  Bot->>API: POST /v1/agent/questions
  Worker->>API: POST /v1/agent/questions/claim
  API-->>Worker: job and lease receipt
  Worker->>Worker: admit_question
  loop until read evidence answers or budget ends
    Worker->>LLM: chat with tools
    Worker->>Archive: search_documents / read_document
  end
  Worker->>API: POST /v1/agent/questions/{id}/renew (while working)
  Worker->>API: POST /v1/agent/questions/{id}/complete
  Bot->>API: GET /v1/agent/questions/{id}
  API-->>Bot: answer or failure
  Bot->>Bot: reply to the message
```

## Pages

- [architecture](/docs/systems/agent/architecture.md): components, trust boundaries, failure modes.
- [http-transport](/docs/systems/agent/http-transport.md): submit, claim and complete contracts.
- [archive](/docs/systems/agent/archive.md): LanceDB, MCP and the GraphQL source.
- [environment](/docs/systems/agent/environment.md): environment variable table.
- [legacy-mapping](/docs/systems/agent/legacy-mapping.md): pre-monorepo names to `chronicler.*`.
- [port-gap-audit](/docs/systems/agent/port-gap-audit.md): stale docs and known bugs.
