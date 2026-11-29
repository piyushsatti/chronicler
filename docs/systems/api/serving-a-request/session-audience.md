# Task database work and audience predicate

How the API borrows database connections and applies the audience predicate. It is a rule inside the API; no other system is party to it.

## Rules

Each independent read task or loader batch borrows its own pooled connection for its bounded database work. There is no request-wide session, transaction or serialization lock. Current authority and the audience specification travel as immutable inputs. Every Document/revision/link projection applies the owning audience predicate.

A business command owns one unit-of-work transaction and binds all repositories/foreign writers to it. Repositories never commit. Required history, in-app notifications and durable work admission share that command transaction. Several mutation roots remain independent commands. Remote provider work holds no database transaction or query connection.

GraphQL commands own independent transactions and replay receipts, and required in-app notification and history effects commit with the originating action. Pure request validation precedes authority SQL. Expected admission failures are values; unexpected failures are an opaque `INTERNAL`. Reads never reconcile or acknowledge rows. The API fails closed for absent services, and external delivery stays asynchronous.

## Enforcement

| Mechanism                                        | Location                                            | Status                                                    |
| ------------------------------------------------ | --------------------------------------------------- | --------------------------------------------------------- |
| Command transaction ownership                    | uow.Runner.Do                                       | existing primitive; full product command use not enforced |
| Scoped Document projections                      | Document specification and scoped-body tests        | partially implemented                                     |
| Task-local batching and complete command writers | product repositories/loaders and mounted acceptance | not enforced until implementation                         |

## Specifications

The [API contract](/docs/systems/api/contracts/graphql-contract.md) and [Go interfaces](/docs/systems/api/graphql-product/interfaces.md) specify actual provider/caller signatures. Pool acquisition/query bounds and concurrent loader limits are accepted in the [performance contract](/docs/systems/api/graphql-product/performance.md).

## Callers

Consumers do not implement competing audience rules. Renderers receive the already scoped body. A shared pgx transaction is never handed to concurrent resolver tasks.

## Related decisions

- [shared/015](/docs/decisions/shared/015-one-session-per-request.md) was amended to session per task with no lock.
- [shared/016](/docs/decisions/shared/016-one-predicate-over-policy.md) retains one audience predicate.
