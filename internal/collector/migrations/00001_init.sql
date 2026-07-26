-- The collection store: what the collector has seen.
--
-- Only the collector reads or writes this. It exists to answer one question -
-- have I already handed this document to the analyzer, and is it still the same
-- document? Rows here are prunable; losing them costs re-analysis, not data.

-- +goose Up

-- One row per source in config/sources.yml, holding the schedule state that is
-- currently a hardcoded map in cmd/collector.
CREATE TABLE source_run (
    source_name   text PRIMARY KEY,
    collector     text        NOT NULL,
    last_run_at   timestamptz,
    last_error    text,
    documents     integer     NOT NULL DEFAULT 0,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

COMMENT ON COLUMN source_run.last_run_at IS
    'Watermark handed to the collector as Params.Since, so a run picks up exactly where the last one stopped.';

-- One row per document ever collected.
--
-- The key is (collector, external_id) because external_id is opaque: each
-- collector produces whatever it can reproduce tomorrow - an article id, a post
-- id, a hash of url and date. content_hash covers only the source fields that
-- feed the text, so it changes when the source is edited but not when our own
-- rendering changes.
CREATE TABLE collector_document (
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

-- Finding the documents still waiting on the analyzer.
CREATE INDEX collector_document_pending
    ON collector_document (analyzed_at)
    WHERE analyzed_at IS NULL;

-- +goose Down

DROP TABLE IF EXISTS collector_document;
DROP TABLE IF EXISTS source_run;
