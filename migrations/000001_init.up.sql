CREATE SCHEMA todoapp;

CREATE TABLE
    todoapp.users (
        id              UUID                                PRIMARY KEY,
        version         BIGINT          NOT NULL            DEFAULT 1,
        full_name       VARCHAR(100)    NOT NULL            CHECK(char_length(full_name) BETWEEN 2 AND 100),
        phone_number    VARCHAR(15)     UNIQUE              CHECK(
            phone_number ~ '^\+[1-9]\d{10,15}$'
        )
    );
 
CREATE TABLE
    todoapp.tasks (
        id              SERIAL                              PRIMARY KEY,
        version         BIGINT          NOT NULL            DEFAULT 1,
        title           VARCHAR(100)    NOT NULL            CHECK(char_length(title) BETWEEN 1 AND 100),
        description     VARCHAR(1000)                       CHECK(char_length(description) BETWEEN 1 AND 1000),
        completed       BOOLEAN         NOT NULL            DEFAULT FALSE,
        created_at      TIMESTAMPTZ     NOT NULL,
        completed_at    TIMESTAMPTZ
 
        CHECK (
            (completed = TRUE AND completed_at IS NOT NULL AND completed_at >= created_at)
            OR
            (completed = FALSE AND completed_at IS NULL)
        ),
 
        author_user_id  UUID            NOT NULL            REFERENCES todoapp.users(id)
    );
 
CREATE INDEX tasks_author_user_id_idx ON todoapp.tasks (author_user_id);
