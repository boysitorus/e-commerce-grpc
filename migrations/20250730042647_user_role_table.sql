-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
CREATE
EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE TABLE user_role
(
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name       varchar not null,
    code       varchar not null unique,
    created_at timestamptz      default now(),
    created_by varchar,
    updated_at timestamptz null,
    updated_by varchar null,
    deleted_at timestamptz null,
    deleted_by varchar null,
    is_deleted boolean          default FALSE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE user_role;
-- +goose StatementEnd
