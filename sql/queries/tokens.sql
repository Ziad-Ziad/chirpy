-- name: AddRefreshToken :one
insert into refresh_tokens (token, created_at, updated_at, user_id, expires_at)
values ($1, now(), now(), $2, $3)
returning *;

-- name: GetUserFromRefreshToken :one
select * 
from refresh_tokens rt
left join users u on u.id = rt.user_id
where token = $1;

-- name: RevokeRefreshtoken :exec
update refresh_tokens
set revoked_at = now(), updated_at = now()
where token = $1;

-- name: CheckRefreshToken :one
select * from refresh_tokens
where token = $1;