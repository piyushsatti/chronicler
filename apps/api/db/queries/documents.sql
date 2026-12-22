-- name: ListDocumentReaders :many
SELECT d.public_id
FROM document_readers dr
JOIN documents d ON d.id = dr.document_id
WHERE dr.member_id = (SELECT members.id FROM members WHERE members.public_id = sqlc.arg(member_id));

