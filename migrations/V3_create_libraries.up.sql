CREATE TABLE IF NOT EXISTS libraries (
    id uuid not null primary key,
    owner_id uuid not null,
    name varchar(255) not null,
    description text,
    is_private boolean not null,
    created_at timestamp default CURRENT_TIMESTAMP not null,

    CONSTRAINT fk_library_owner 
        FOREIGN KEY (owner_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);