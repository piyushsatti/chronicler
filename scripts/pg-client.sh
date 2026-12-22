# shellcheck shell=bash
# Shared by the database scripts: one pinned PostgreSQL client and one way to hand
# it a connection URL. Source it; do not run it.

# pg_dump reads servers of its own major version or older, so the client major must
# be at least the hosted server's. Keep the minor current too: since the fix for
# CVE-2026-6460 a server stores an internal pg_attver option on every column, and an
# older client copies it into the dump, which other servers then refuse to load.
pg_client_image='postgres:17.12-alpine@sha256:84962f84a57fd2e6333de040999ad81cb6497e10bbf428579955fec06c5db325'

# The API's pgxpool reads pool_* settings from the same URL, but libpq rejects them
# as unknown parameters. Drop those; keep the rest.
strip_pool_params() {
  local url="$1" base query part out=""
  local -a parts
  if [[ "$url" != *\?* ]]; then printf '%s' "$url"; return; fi
  base="${url%%\?*}"
  query="${url#*\?}"
  IFS='&' read -r -a parts <<<"$query"
  for part in "${parts[@]}"; do
    if [[ -z "$part" || "$part" == pool_* ]]; then continue; fi
    out+="${out:+&}$part"
  done
  printf '%s%s' "$base" "${out:+?$out}"
}

# pg_client NAME [docker run options] -- COMMAND...
# Runs COMMAND in the client container against the database URL held in the variable
# NAME. COMMAND finds the URL, without its password, in $PG_URL. The URL is never
# printed: it carries the password.
pg_client() {
  local name="$1" url scheme rest pass="" userinfo
  shift
  url="${!name:-}"
  if [[ -z "$url" ]]; then
    echo "$name is not set" >&2
    return 1
  fi
  if [[ "$url" != postgres://* && "$url" != postgresql://* ]]; then
    echo "$name must be a postgres:// or postgresql:// URL" >&2
    return 1
  fi
  local -a options=()
  while [[ "$1" != -- ]]; do options+=("$1"); shift; done
  shift
  # Other host users can read arguments in the process table, so the password moves
  # to PGPASSWORD and the URL keeps only the user and host.
  url="$(strip_pool_params "$url")"
  scheme="${url%%://*}"
  rest="${url#*://}"
  if [[ "${rest%%/*}" == *@* ]]; then
    userinfo="${rest%%@*}"
    if [[ "$userinfo" == *:* ]]; then
      pass="${userinfo#*:}"
      rest="${userinfo%%:*}@${rest#*@}"
    fi
  fi
  # The URL percent-encodes reserved characters; PGPASSWORD needs them decoded.
  pass="${pass//\\/\\\\}"
  # `-e NAME` copies each value from this process, so neither is on a command line.
  PGPASSWORD="$(printf '%b' "${pass//%/\\x}")" PG_URL="$scheme://$rest" \
    docker run --rm -e PGPASSWORD -e PG_URL "${options[@]}" "$pg_client_image" "$@"
}
