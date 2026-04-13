CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       username VARCHAR(50) UNIQUE NOT NULL,
                       password_hash TEXT NOT NULL,
                       created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE images (
                        id         SERIAL PRIMARY KEY,
                        user_id    INT REFERENCES users(id) ON DELETE CASCADE,
                        filename   TEXT NOT NULL,
                        filepath   TEXT NOT NULL,
                        created_at TIMESTAMP DEFAULT NOW()
);