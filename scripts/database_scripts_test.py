#!/usr/bin/env python3
"""The database scripts against real PostgreSQL containers. Needs Docker."""

from __future__ import annotations

import os
import re
import subprocess
import tempfile
import time
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[1]
IMAGE_RE = re.compile(r"^pg_client_image='([^']+)'$", re.MULTILINE)
IMAGE = IMAGE_RE.findall((REPO / "scripts/pg-client.sh").read_text())[0]
# Reserved characters, percent-encoded in the URL as a provider would show them.
PASSWORD, ENCODED = "p@ss/w%rd", "p%40ss%2Fw%25rd"

SOURCE_SQL = r"""
CREATE EXTENSION pgcrypto;
CREATE TABLE members (id bigserial PRIMARY KEY, name text NOT NULL);
CREATE TABLE quests (id bigserial PRIMARY KEY, dm bigint NOT NULL REFERENCES members,
                     notes text);
CREATE VIEW member_names AS SELECT name FROM members;
INSERT INTO members (name) SELECT 'member ' || n FROM generate_series(1, 40) n;
INSERT INTO quests (dm, notes) VALUES (1, E'two\nlines and \\.'), (2, NULL);
"""
# What a new Supabase project does: its Data API roles get every new public table.
SUPABASE_SQL = """
CREATE ROLE anon; CREATE ROLE authenticated;
GRANT USAGE ON SCHEMA public TO anon, authenticated;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO anon, authenticated;
"""


def run(*args: str, stdin: str | None = None) -> str:
    done = subprocess.run(args, check=True, capture_output=True, text=True, input=stdin)
    return done.stdout.strip()


class Database:
    def __init__(self) -> None:
        self.id = run(
            "docker", "run", "-d", "-e", f"POSTGRES_PASSWORD={PASSWORD}", IMAGE
        )
        template = "{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}"
        host = run("docker", "inspect", "-f", template, self.id)
        # pool_* belongs to the API's pgxpool; the scripts must drop it.
        self.url = f"postgres://postgres:{ENCODED}@{host}:5432/postgres?sslmode=disable&pool_max_conns=4"
        for _ in range(60):
            # Over TCP: the image's first, temporary server listens only on its socket.
            probe = ["docker", "exec", self.id, "pg_isready", "-q", "-h", "127.0.0.1"]
            if subprocess.run(probe, check=False).returncode == 0:
                return
            time.sleep(0.5)
        raise RuntimeError("PostgreSQL did not start")

    def sql(self, statement: str) -> str:
        psql = ["psql", "-X", "-q", "-At", "-v", "ON_ERROR_STOP=1", "-U", "postgres"]
        return run("docker", "exec", "-i", self.id, *psql, stdin=statement)

    def remove(self) -> None:
        run("docker", "rm", "-fv", self.id)


class DatabaseScriptsTest(unittest.TestCase):
    source: Database
    dump: str

    @classmethod
    def setUpClass(cls) -> None:
        cls.source = Database()
        cls.addClassCleanup(cls.source.remove)
        cls.source.sql(SOURCE_SQL)
        folder = tempfile.TemporaryDirectory()
        cls.addClassCleanup(folder.cleanup)
        cls.dump = cls.script(
            "backup-db", "-u", folder.name, DATABASE_URL=cls.source.url
        ).stdout.strip()

    def setUp(self) -> None:
        self.target = Database()
        self.addCleanup(self.target.remove)
        self.target.sql(SUPABASE_SQL)

    @staticmethod
    def script(name: str, *args: str, **env: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [str(REPO / "scripts" / name), *args],
            env={**os.environ, **env},
            capture_output=True,
            text=True,
            check=False,
        )

    def restore(self, *args: str) -> subprocess.CompletedProcess[str]:
        return self.script("restore-db", *args, TARGET_DATABASE_URL=self.target.url)

    def test_restore_is_complete_and_closed_to_the_data_api(self) -> None:
        result = self.restore(self.dump)
        assert result.returncode == 0, result.stderr
        assert result.stdout.strip() == "restored 2 tables, 42 rows"
        notes = "SELECT notes FROM quests WHERE id = 1"
        assert self.target.sql(notes) == self.source.sql(notes)
        assert (
            self.target.sql("INSERT INTO members (name) VALUES ('next') RETURNING id")
            == "41"
        )
        self.target.sql("CREATE TABLE later (id int)")
        for relation in ("members", "quests", "member_names", "later"):
            for role in ("anon", "authenticated"):
                grant = f"SELECT has_table_privilege('{role}', '{relation}', 'SELECT')"
                assert self.target.sql(grant) == "f", (role, relation)

    def test_replaces_only_when_asked_and_never_a_live_target(self) -> None:
        assert self.restore(self.dump).returncode == 0
        self.target.sql("DELETE FROM quests")
        refused = self.restore(self.dump)
        assert refused.returncode != 0
        assert "not empty" in refused.stderr
        assert self.target.sql("SELECT count(*) FROM quests") == "0"
        assert self.restore("-r", self.dump).returncode == 0
        assert self.target.sql("SELECT count(*) FROM quests") == "2"
        self.target.sql(
            "COMMENT ON SCHEMA public IS 'chronicler: live'; DELETE FROM quests"
        )
        live = self.restore("-r", self.dump)
        assert live.returncode != 0
        assert "marked live" in live.stderr
        assert self.target.sql("SELECT count(*) FROM quests") == "0"

    def test_failed_restore_leaves_the_target_unchanged(self) -> None:
        self.target.sql("CREATE TABLE keep (id int); INSERT INTO keep VALUES (7)")
        with tempfile.NamedTemporaryFile() as cut:
            whole = Path(self.dump).read_bytes()
            cut.write(whole[: len(whole) - 200])
            cut.flush()
            assert self.restore("-r", cut.name).returncode != 0
        assert self.target.sql("SELECT id FROM keep") == "7"

    def test_nightly_pulls_with_a_read_only_role_and_keeps_the_newest(self) -> None:
        self.source.sql(f"""
            CREATE ROLE chronicler_backup LOGIN PASSWORD '{PASSWORD}';
            GRANT pg_read_all_data TO chronicler_backup;
        """)
        url = self.source.url.replace("//postgres:", "//chronicler_backup:")
        with tempfile.TemporaryDirectory() as folder:
            for day in ("01", "02", "03"):
                Path(folder, f"chronicler-202601{day}T000000Z.dump").write_text("old")
            result = self.script("backup-nightly", folder, DATABASE_URL=url, KEEP="2")
            assert result.returncode == 0, result.stderr
            assert "restored 2 tables, 42 rows" in result.stdout
            left = sorted(path.name for path in Path(folder).iterdir())
            assert len(left) == 2, left
            assert left[0] == "chronicler-20260103T000000Z.dump"

    def move(self, *args: str, **env: str) -> subprocess.CompletedProcess[str]:
        urls = {
            "DATABASE_URL": self.source.url,
            "NEXT_DATABASE_URL": self.target.url,
        }
        return self.script("move-db", *args, **{**urls, **env})

    def test_move_rehearses_again_and_again_but_switches_once(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            for _ in range(2):
                rehearsal = self.move("rehearse", folder)
                assert rehearsal.returncode == 0, rehearsal.stderr
                assert "restored 2 tables, 42 rows" in rehearsal.stdout
            assert self.move("state").stdout.strip() == "waiting"
            assert self.move("switch", folder).returncode == 0
            assert self.move("state").stdout.strip() == "live"
            self.target.sql("INSERT INTO members (name) VALUES ('written after')")
            for mode in ("rehearse", "switch"):
                assert self.move(mode, folder).returncode != 0, mode
            assert self.target.sql("SELECT count(*) FROM members") == "41"
            # Not reachable is not the same as not live.
            lost = self.move(
                "state", NEXT_DATABASE_URL="postgres://x:y@127.0.0.1:1/postgres"
            )
            assert lost.returncode != 0
            assert lost.stdout.strip() == ""
            assert self.move("undo").returncode == 0
            assert self.move("rehearse", folder).returncode == 0

    def test_a_leftover_live_mark_is_not_taken_for_a_finished_move(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            assert self.move("switch", folder).returncode == 0
        # The app went back to the current database, but the mark could not be removed.
        leftover = self.move("state", RUNNING_DATABASE_URL=self.source.url)
        assert leftover.returncode != 0, leftover.stdout
        assert "still runs on the current database" in leftover.stderr
        assert ENCODED not in leftover.stderr
        # The app runs on the next database: done, also after a password change.
        for url in (self.target.url, self.target.url.replace(ENCODED, "older")):
            done = self.move("state", RUNNING_DATABASE_URL=url)
            assert done.stdout.strip() == "live", done.stderr

    def test_never_copies_a_database_onto_itself(self) -> None:
        with tempfile.TemporaryDirectory() as folder:
            same = self.move("rehearse", folder, NEXT_DATABASE_URL=self.source.url)
            assert same.returncode != 0
            assert "same database" in same.stderr
        assert self.source.sql("SELECT count(*) FROM members") == "40"


if __name__ == "__main__":
    unittest.main()
