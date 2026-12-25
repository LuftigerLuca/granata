-- +goose Up
CREATE TYPE demo_status AS ENUM ('uploading', 'waiting', 'running', 'done', 'failed');
-- Why an import failed: the file ends too early, is damaged, or anything else.
CREATE TYPE demo_problem AS ENUM ('incomplete', 'damaged', 'internal');

-- An uploaded demo and the state of its processing (package demos). The table is also the
-- queue: the oldest row that is waiting is next. The file is named like the id and only
-- exists until the processing has ended.
CREATE TABLE demo_imports (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id   uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    file_name  text        NOT NULL CHECK (char_length(file_name) BETWEEN 1 AND 255),
    size       bigint      NOT NULL CHECK (size > 0),
    received   bigint      NOT NULL DEFAULT 0,
    status     demo_status NOT NULL DEFAULT 'uploading',
    problem    demo_problem,
    attempts   integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT demo_imports_received_range CHECK (received BETWEEN 0 AND size),
    CONSTRAINT demo_imports_problem_when_failed CHECK ((status = 'failed') = (problem IS NOT NULL))
);
CREATE INDEX demo_imports_owner_idx ON demo_imports (owner_id, created_at DESC);
CREATE INDEX demo_imports_unfinished_idx ON demo_imports (status, updated_at) WHERE status IN ('uploading', 'waiting', 'running');

-- +goose Down
DROP TABLE demo_imports;
DROP TYPE demo_problem;
DROP TYPE demo_status;
