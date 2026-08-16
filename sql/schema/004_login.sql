-- +goose Up
alter table users drop column password;
-- IMPORTANT: we use a temporary default to safely backfill existing rows cuz of the NOT NULL constraint
-- then immediately drop default so the database will force insert queries to include the hashed_password
alter table users add column hashed_password text not null default 'unset';
alter table users alter column hashed_password drop default;

-- +goose Down
alter table users add column password text not nill default 'unset';
alter table users drop column hashed_password;
