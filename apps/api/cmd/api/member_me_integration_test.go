//go:build integration

package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/piyushsatti/chronicler/apps/api/internal/platform/auth"
)

func TestProductionChainMemberMeUsesCurrentRoles(t *testing.T) {
	f := newAuthorityDBFixture(t)
	m := f.member(t, auth.Player)
	handle := "custom-" + m.publicID
	f.exec(t, `UPDATE members SET handle=$2,display_name='Current Name' WHERE id=$1`, m.rowID, handle)
	token := f.token(t, m.publicID, auth.Admin, auth.DM)
	for _, roles := range [][]string{{"player"}, {"dm", "archon"}, {"admin"}, {"player"}} {
		f.exec(t, `UPDATE members SET roles=$2 WHERE id=$1`, m.rowID, roles)
		data, code, raw := authorityGraphResult(t, f.handler, token, memberMeQuery, nil)
		var got map[string]any
		if err := json.Unmarshal(data["memberMe"], &got); err != nil || code != "" {
			t.Fatalf("me=%s code=%q err=%v", raw, code, err)
		}
		wantRoles := []any{}
		for _, role := range roles {
			wantRoles = append(wantRoles, role)
		}
		want := map[string]any{"id": m.publicID, "handle": handle, "displayName": "Current Name", "roles": wantRoles}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("me=%v want=%v", got, want)
		}
	}
}

func TestProductionChainMemberMeTypedFailures(t *testing.T) {
	f := newAuthorityDBFixture(t)
	m := f.member(t, auth.Player)
	token := f.token(t, m.publicID, auth.Admin)
	for _, badToken := range []string{"", "invalid-bearer"} {
		assertAuthorityGraphCode(t, f.handler, badToken, memberMeQuery, "FORBIDDEN")
	}
	f.exec(t, `UPDATE members SET status='inactive' WHERE id=$1`, m.rowID)
	assertAuthorityGraphCode(t, f.handler, token, memberMeQuery, "FORBIDDEN")
	f.exec(t, `UPDATE members SET status='active' WHERE id=$1`, m.rowID)
	assertAuthorityGraphCode(t, f.handler, token, memberMeQuery, "")
	f.runtime.Pool.Close()
	assertAuthorityGraphCode(t, f.handler, token, memberMeQuery, "INTERNAL")
}
