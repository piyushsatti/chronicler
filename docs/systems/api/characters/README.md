# Ownership is one relation in code, and two live writes bypass it anyway

**Map:** [systems.md](/docs/README.md)

## What it is

A character has exactly one owner, `characters.owner_id`, set once at creation and checked in code on every write. It is never an editable table row. [D14](/docs/decisions/D14-Ownership-Is-Code-Override-Is-Declared.md)

## Interfaces

| Interface                                                                | Role                       |
| ------------------------------------------------------------------------ | -------------------------- |
| [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md) | Ownership and bypass rules |

## Implemented by

| App        | Local docs                                |
| ---------- | ----------------------------------------- |
| `apps/api` | [api system](/docs/systems/api/README.md) |
| `apps/web` | [web system](/docs/systems/web/README.md) |

## Requirements

R-ids for this system: [../requirements/by-system/characters.md](/docs/requirements/by-system/characters.md) (when present). Index: [../requirements/index.md](/docs/requirements/index.md).
