# How identity lifecycle should work

**Map:** [systems.md](/docs/README.md)

## What it is

Sibling to `Authorization.md`: that page covers WHAT a token authorizes; this page covers the LIFE
of the identity that holds it, birth to death. States the requirements and the structure that
satisfies them. **Deliberately says nothing about how much code would change, in what order, or
whether it is affordable.** Those are separate questions and answering them here would let cost
quietly edit the requirements.

## Interfaces

| Interface                                                                | Role                            |
| ------------------------------------------------------------------------ | ------------------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md) | Who you are and what you may do |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/identity-lifecycle.md](/docs/requirements/by-system/identity-lifecycle.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).

## Pages

- [auth-flow](/docs/systems/api/identity-lifecycle/auth-flow.md): Discord OAuth and hybrid v2 JWT claims.
- [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md): how the API reads authority live and where overrides are declared.
