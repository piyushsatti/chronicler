//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/piyushsatti/chronicler/apps/api/internal/login"
	"github.com/piyushsatti/chronicler/apps/api/internal/platform/auth"
)

func assertUnreadCount(t *testing.T, f *authorityDBFixture, token, want string) {
	t.Helper()
	data, code, raw := authorityGraphResult(t, f.handler, token, unreadCountQuery, nil)
	if code != "" || string(data["myUnreadNotificationCount"]) != want {
		t.Fatalf("unread count=%s want=%s", raw, want)
	}
}

func TestNotificationsUnreadCountIsScopedToTheCallerAndWritesNothing(t *testing.T) {
	f := newAuthorityDBFixture(t)
	a, b, c := f.member(t, auth.Player), f.member(t, auth.Player), f.member(t, auth.Player)
	f.exec(t, `INSERT INTO notifications (member_id,kind,subject_type,subject_id,read_at) VALUES
        ($1,'quest_notice','quest',NULL,NULL),($1,'quest_notice','quest',-1,NULL),($1,'read_notice',NULL,NULL,now()),
        ($2,'quest_notice',NULL,NULL,NULL),($2,'event_notice',NULL,NULL,NULL),($2,'other_notice',NULL,NULL,NULL)`, a.rowID, b.rowID)
	snapshot := func() string {
		var got string
		err := f.pool.QueryRow(context.Background(), `SELECT COALESCE(jsonb_agg(to_jsonb(n) ORDER BY n.id),'[]'::jsonb)::text
            FROM notifications n WHERE member_id=ANY($1::bigint[])`, []int64{a.rowID, b.rowID, c.rowID}).Scan(&got)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	before := snapshot()
	for range 2 {
		// Signed staff role claims do not widen the actual recipient scope.
		assertUnreadCount(t, f, f.token(t, a.publicID, auth.Admin), "2")
		assertUnreadCount(t, f, f.token(t, b.publicID, auth.Admin), "3")
		assertUnreadCount(t, f, f.token(t, c.publicID, auth.Admin), "0")
	}
	if after := snapshot(); after != before {
		t.Fatalf("count changed notifications: before=%s after=%s", before, after)
	}
}

func TestNotificationsUnreadCountRejectsBadCredentialsAndInactiveMembers(t *testing.T) {
	f := newAuthorityDBFixture(t)
	m := f.member(t, auth.Player)
	token := f.token(t, m.publicID, auth.Admin)
	expired, err := login.Mint(f.cfg.JWTSecret, login.Claims{MemberID: m.publicID, Roles: []auth.Role{auth.Admin}, Exp: time.Now().Add(-time.Hour).Unix()})
	if err != nil {
		t.Fatal(err)
	}
	assertUnreadCount(t, f, token, "0")
	for _, bad := range []string{"", "invalid-bearer", expired} {
		assertAuthorityGraphCode(t, f.handler, bad, unreadCountQuery, "FORBIDDEN")
	}
	f.exec(t, `UPDATE members SET status='inactive' WHERE id=$1`, m.rowID)
	assertAuthorityGraphCode(t, f.handler, token, unreadCountQuery, "FORBIDDEN")
	f.exec(t, `DELETE FROM members WHERE id=$1`, m.rowID)
	assertAuthorityGraphCode(t, f.handler, token, unreadCountQuery, "FORBIDDEN")
}

func TestNotificationsUnreadCountHundredRowsRemainExact(t *testing.T) {
	f := newAuthorityDBFixture(t)
	m := f.member(t, auth.Player)
	f.exec(t, `INSERT INTO notifications (member_id,kind) SELECT $1,'badge_boundary' FROM generate_series(1,100)`, m.rowID)
	assertUnreadCount(t, f, f.token(t, m.publicID), "100")
}
