-- +goose Up

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE tasks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),

    title VARCHAR(255) NOT NULL,
    description TEXT,

    created_by BIGINT NOT NULL,
    assigned_to BIGINT,

    status VARCHAR(50) NOT NULL DEFAULT 'TODO',

    is_deleted BOOLEAN NOT NULL DEFAULT FALSE
);


-- +goose Down

DROP TABLE tasks;

DROP EXTENSION IF EXISTS "uuid-ossp";