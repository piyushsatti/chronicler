package document

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/piyushsatti/chronicler/apps/api/internal/platform/db"
)

// SQLViewer is shared input to the Specification SQL interpreter.
type SQLViewer struct {
	ID            pgtype.UUID
	Roles         []string
	Handle        string
	Admin, LiveDM bool
	Readers       []pgtype.UUID
}

func SQLScope(scope ViewerScope) SQLViewer {
	v := SQLViewer{Roles: []string{}, Readers: []pgtype.UUID{}}
	if !scope.Authenticated() {
		return v
	}
	id, err := db.ParseUUID(scope.MemberID)
	if err != nil {
		return v
	}
	v.ID, v.Handle, v.Admin, v.LiveDM = id, scope.Handle, scope.Privileged(), scope.IsDM
	for _, role := range scope.Roles {
		v.Roles = append(v.Roles, string(role))
	}
	for reader := range scope.ReaderOf {
		if id, err := db.ParseUUID(reader); err == nil {
			v.Readers = append(v.Readers, id)
		}
	}
	return v
}
