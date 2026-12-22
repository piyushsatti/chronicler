-- name: GetCharacter :one
SELECT c.public_id AS id,
       c.short_code,
       c.name,
       o.public_id AS owner_id,
       c.status,
       b.public_id AS backstory_id,
       r.public_id AS region_id,
       c.player_xp AS pcxp
FROM characters c
JOIN members o ON o.id = c.owner_id
LEFT JOIN backstories b ON b.id = c.backstory_id
LEFT JOIN regions r ON r.id = c.region_id
WHERE c.public_id = $1;

