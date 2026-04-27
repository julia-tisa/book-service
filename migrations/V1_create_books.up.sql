CREATE TABLE IF NOT EXISTS book (
    id uuid not null primary key,
    title varchar(255) not null,
    author varchar(255) not null,
    year int not null,
    created_at timestamp default CURRENT_TIMESTAMP not null,
    updated_at timestamp default CURRENT_TIMESTAMP not null
);