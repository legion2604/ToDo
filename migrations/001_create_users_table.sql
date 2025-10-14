CREATE TABLE users
(
    id serial PRIMARY KEY,
    email text,
    password text,
    refresh_token text,
    username text
);

ALTER TABLE users OWNER TO postgres;
