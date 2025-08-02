-- +goose Up
-- +goose StatementBegin
SELECT 'up SQL query';
CREATE TABLE "user"
(
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name  varchar not null,
    email      varchar not null unique,
    password   varchar not null,
    role_code  varchar references user_role (code),
    created_at timestamptz      default now(),
    created_by varchar,
    updated_at timestamptz,
    updated_by varchar,
    deleted_at timestamptz,
    deleted_by varchar,
    is_deleted boolean          default FALSE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
DROP TABLE "user";
-- +goose StatementEnd
