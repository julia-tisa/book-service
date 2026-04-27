CREATE TABLE IF NOT EXISTS users (
    id uuid not null primary key,
    email varchar(255) not null unique,
    name varchar(255) not null,
    created_at timestamp default CURRENT_TIMESTAMP not null
);