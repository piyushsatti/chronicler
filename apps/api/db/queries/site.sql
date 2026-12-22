-- name: CountMembersSite :one
SELECT count(*)::int FROM members WHERE status = 'active';

