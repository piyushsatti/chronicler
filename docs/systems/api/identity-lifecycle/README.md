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

- [HLR-API-022](/docs/requirements/hlrs/HLR-API-022.md): A session ends by expiry, logout or revocation, distinguishably.
- [HLR-API-023](/docs/requirements/hlrs/HLR-API-023.md): Session expiry is a designed experience.
- [HLR-API-024](/docs/requirements/hlrs/HLR-API-024.md): A compromised token can be revoked before expiry.
- [HLR-API-025](/docs/requirements/hlrs/HLR-API-025.md): No in-app account-death transition.
- [HLR-API-026](/docs/requirements/hlrs/HLR-API-026.md): Every identity-lifecycle transition leaves a record.
- [HLR-API-027](/docs/requirements/hlrs/HLR-API-027.md): Provisioning a member and authorizing it are separate mechanisms.

## Pages

- [auth-flow](/docs/systems/api/identity-lifecycle/auth-flow.md): Discord OAuth and hybrid v2 JWT claims.
- [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md): how the API reads authority live and where overrides are declared.
