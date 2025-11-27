CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    full_name TEXT NOT NULL,
    username  TEXT NOT NULL UNIQUE,
    email     TEXT,
    phone     TEXT,
    password  TEXT NOT NULL
);