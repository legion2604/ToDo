CREATE TABLE notes
(
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    user_id INTEGER NOT NULL
        CONSTRAINT notes_users_id_fk
            REFERENCES users(id),
    completed BOOLEAN DEFAULT FALSE
);

ALTER TABLE notes OWNER TO postgres;
