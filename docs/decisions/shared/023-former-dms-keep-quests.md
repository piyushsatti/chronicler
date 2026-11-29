---
first-taken: 2026-10-29
last-updated: 2026-10-29
---

# 023: Former DMs keep management of the quests they own

## Context

Quest management uses the quest's recorded DM identity. Creating a quest separately checks current approved DM authority, with existing privileged overrides. The audit asked whether losing DM authority should also remove management of existing quests. The boundary is described in [live-authority](/docs/systems/api/identity-lifecycle/live-authority.md).

## Decision

The user ruled: "keep today's behaviour. A former DM still manages the quests they own."

Retain ownership-based authorization through the existing authorization Specification. Losing the DM role or approved DM-profile status does not remove the ability to update, transition, close, select participants for, delete, or synchronize one's existing quests. Foreign-quest ownership checks and existing admin/platform-owner overrides remain in force. Creating another quest still uses the current approved-DM gate and existing privileged overrides.

## Reasoning

The user's ruling is to keep today's behaviour.

## Options turned down

- **Requiring current DM authority for owned-quest management.** It contradicts the user's ruling and prevents former DMs from closing or maintaining existing quests.
- **Adding a separate former-DM permission.** It duplicates the recorded quest ownership rule.

## Consequences

- This converges on the quest's recorded DM as the single ownership authority for its management. Demotion changes creation eligibility without changing ownership.
- The audit's finding 22 is dropped as a defect; this decision records the accepted behavior.
- Enforced by: `TestFormerDMRetainsOwnedQuestManagement` pins owned management, foreign denial, and creation denial after role removal or loss of profile approval. `Policy.decideQuestReadRule` and `Policy.decideQuestContentRule` own those checks.
- Reopen if: the user chooses to transfer or suspend existing quest ownership on demotion.
- Reopen if: a management operation authorizes former DMs through a different ownership rule.
