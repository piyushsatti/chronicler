---
first-taken: 2026-07-27
last-updated: 2026-07-27
---

# 008: A denied request says denied

## Context

A denied request had to be either distinguishable from not-found or not. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

**A denied request says denied.** `FORBIDDEN`, distinguishable from not-found. The caller learns the resource exists and that they may not have it.

## Reasoning

Uniform not-found would buy an enumeration defence at a real cost to legitimate users, and [shared/007](/docs/decisions/shared/007-ownership-is-code.md) already made the exposure small enough not to need it.

## Options turned down

- **Uniform not-found.** It buys the enumeration defence at a real cost to legitimate users. A DM who lost a role sees "not found" for a quest they can see in their own history, and support cannot distinguish "the thing is gone" from "your access is gone", because the server did not tell them apart. Paying that for the bounded exposure is a bad trade.
- **Not-found for anonymous, denied for members.** Defensible, and the strongest of the three. Rejected on proportionality: two behaviours keyed on identity is more surface to get right and to test. Kept as the escalation if document-id probing ever shows up in logs.

## Consequences

- This ruling remains binding until a reopen trigger fires or a new ADR supersedes it.
- Enforced by: not enforced unless the related interface names a schema check, test, or CI job.
- Reopen if: a written ADR supersedes this decision.
