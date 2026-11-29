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

How a question moves between Discord, the API, the worker, Archive and LiteLLM:

```mermaid
flowchart LR
  Discord["apps/discord"]
  API["apps/api"]
  Worker["chronicler-agent"]
  Archive["chronicler-archive"]
  LiteLLM["LiteLLM"]
  Discord -->|"POST question + poll GET"| API
  Worker -->|"claim + complete/failed"| API
  Worker -->|"MCP search/read"| Archive
  Worker -->|"chat"| LiteLLM
  Archive -->|"embed / optional rerank"| LiteLLM
  Archive -->|"anonymous GraphQL"| API
```

## Pages

- [architecture](/docs/systems/agent/architecture.md): components, trust boundaries, failure modes.
- [http-transport](/docs/systems/agent/http-transport.md): submit, claim and complete contracts.
- [archive](/docs/systems/agent/archive.md): LanceDB, MCP and the GraphQL source.
- [environment](/docs/systems/agent/environment.md): environment variable table.
- [legacy-mapping](/docs/systems/agent/legacy-mapping.md): pre-monorepo names to `chronicler.*`.
- [port-gap-audit](/docs/systems/agent/port-gap-audit.md): stale docs and known bugs.
