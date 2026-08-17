-- name: CreateChirp :one
insert into chirps(id, body, user_id, created_at, updated_at)
values($1, $2, $3, now(), now())
returning *;

-- name: GetAllChirps :many
select * from chirps order by created_at ASC;

-- name: GetChirp :one
select * from chirps where id = $1;

-- name: GetChirpUserId :one
select user_id from chirps where id = $1;

-- name: DeleteChirp :exec
delete from chirps
where id = $1 and user_id = $2;

-- name: GetChirpsByUser :many
select * from chirps where user_id = $1;