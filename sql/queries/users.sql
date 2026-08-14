-- name: CreateUser :one
insert into users (id, created_at, updated_at, email, password) 
values ($1, now(), now(), $2, $3) 
returning *;

-- name: DeleteAllUsers :exec
delete from users;

-- name: GetUserById :one
select * from users where id = $1;
