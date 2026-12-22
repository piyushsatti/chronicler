# Moving the production database to Supabase

A temporary page. It is deleted, with `scripts/move-db` and the `database_move` input, once production runs on Supabase and the old database is gone.

The move is a release like any other: GitHub Actions does it, from a tag ([operations/002](/docs/decisions/operations/002-github-actions-owns-releases.md)). The `database_move` input of [`deploy-release.yml`](/.github/workflows/deploy-release.yml) says how far it goes, and [`scripts/move-db`](/scripts/move-db) does the copying.

| `database_move` | What a release does                                                                                        | Production runs on      |
| --------------- | ---------------------------------------------------------------------------------------------------------- | ----------------------- |
| `none`          | Nothing extra                                                                                              | `DATABASE_URL`          |
| `rehearse`      | Copies production into Supabase, over the previous rehearsal, while the app keeps running                  | `DATABASE_URL`          |
| `switch`        | Once: stops the API and the bot, copies, marks Supabase live. Later releases see the mark and copy nothing | `SUPABASE_DATABASE_URL` |

## Before the first rehearsal

1. Create the Supabase project in Singapore (`ap-southeast-1`), on PostgreSQL 17, with the Data API off. Chronicler never uses it.
2. Add the environment secret `SUPABASE_DATABASE_URL` to `production`: the **session pooler** URI on port 5432, with the password percent-encoded and `?sslmode=require` at the end. The direct connection is IPv6 only, and the workflow rejects the transaction pooler on 6543. Keep `DATABASE_URL` as it is.

Without that secret a release stops before it touches anything.

## Rehearsal

Release as usual. The step "Copy the database to Supabase" prints the number of tables and rows it restored and the size of the copy, and fails unless every table has as many rows as the dump. A failed rehearsal stops the release while the old one is still running.

The copy is private: `restore-db` recreates the `public` schema, so `anon` and `authenticated` can read nothing in it.

## Nightly backup

Set up the [nightly pull](/docs/systems/operations/database-backups.md#nightly-pull) against Supabase after the first rehearsal, and run it once by hand. The read-only role is created in Supabase, because a dump does not carry roles. Its user name at the pooler is `chronicler_backup.<project>`. Until the switch it pulls the rehearsal copy, which proves the path; from the switch on, the same timer pulls production with nothing to change.

## Switch

Set `database_move: switch` in [`deploy-production.yml`](/.github/workflows/deploy-production.yml) and release. The site is down from the stop until the new containers are healthy. The release then takes its usual restore point, from Supabase.

If anything fails before the end of `backend`, the rollback step starts the previous images on `DATABASE_URL` again and removes the mark. The old database was only read. Anything written on Supabase in the moments between the start and the failed check stays behind there, so keep people off the site until the release is done.

A release that cannot reach Supabase stops before it stops the app. It never takes an unreachable live database for one that still needs a copy.

If the rollback could not remove the mark, the next `switch` or `rehearse` stops with "marked live" and changes nothing. The app is on the old database and Supabase holds an older copy. Check that nothing on Supabase is needed, then remove the mark in Supabase's SQL editor with `COMMENT ON SCHEMA public IS NULL;` and release again.

## The old database

Take the backup that is kept once the switch is healthy: run `scripts/backup-nightly` against the old database, with a folder of its own, because the nightly folder keeps only the newest 14. Nothing writes to the old database by then. When that backup has restored and its totals match, the old database can be deleted; there is no going back to it afterwards. Later releases do not connect to it, but the secret `DATABASE_URL` must stay until this page is removed.

Until it is deleted, setting `database_move` to `none` and releasing puts production back on `DATABASE_URL`. **Anything written since the switch stays in Supabase only.** A later `switch` then stops at the mark, as above, so it never picks one of the two by itself.
