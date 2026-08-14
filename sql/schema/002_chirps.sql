-- +goose Up
create table chirps(
    id uuid primary key,
    body text not null,
    user_id uuid references users(id) on delete cascade,
    created_at timestamp not null,
    updated_at timestamp not null
);

-- +goose Down
drop table chirps;
