-- name: CreateUser :one
insert into users (id, created_at, updated_at, email, hashed_password) 
values ($1, now(), now(), $2, $3) 
returning *;

-- name: DeleteAllUsers :exec
delete from users;

-- name: GetUserById :one
select * from users where id = $1;

-- name: AuthenticateUser :one
select * from users where email = $1;

-- name: UpdateUser :exec
update users
set email = $1, hashed_password = $2
where id = $3;

-- name: UpgradeUser :exec
update users
set is_chirpy_red = true
where id = $1;