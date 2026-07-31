-- +goose Up

CREATE TABLE source_run (
    source_name   text PRIMARY KEY,
    collector     text        NOT NULL,
    last_run_at   timestamptz,
    last_error    text,
    documents     integer     NOT NULL DEFAULT 0,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS document (
    collector      text        NOT NULL,
    external_id    text        NOT NULL,
    content_hash   text        NOT NULL,
    kind           text,
    source_name    text        NOT NULL,
    source_url     text,
    reference_date timestamptz,
    first_seen_at  timestamptz NOT NULL DEFAULT now(),
    last_seen_at   timestamptz NOT NULL DEFAULT now(),
    analyzed_at    timestamptz,
    PRIMARY KEY (collector, external_id)
);

CREATE INDEX IF NOT EXISTS document_pending
    ON document (analyzed_at)
    WHERE analyzed_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS document;
DROP TABLE IF EXISTS source_run;
