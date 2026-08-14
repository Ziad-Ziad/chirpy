-- name: CreateChirp :one
insert into chirps(id, body, user_id, created_at, updated_at)
values($1, $2, $3, now(), now())
returning *;

-- name: GetAllChirps :many
select * from chirps order by created_at ASC;

-- name: GetChirp :one
select * from chirps where id = $1;