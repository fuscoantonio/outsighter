-- +goose Up

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE event (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title                text NOT NULL,
    start_time           timestamptz,
    end_time             timestamptz,
    start_time_precision text,
    duration_type        text,
    location_text        text,
    geom                 geography(Point, 4326),
    categories           text[] NOT NULL DEFAULT '{}',
    tags                 text[] NOT NULL DEFAULT '{}',
    organizer            text,
    mood                 text,
    is_family_friendly   boolean,
    status               text NOT NULL DEFAULT 'confirmed',
    mention_count        integer NOT NULL DEFAULT 0,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX event_geom     ON event USING gist (geom);
CREATE INDEX event_window   ON event (start_time, end_time);
CREATE INDEX event_title_tr ON event USING gin (title gin_trgm_ops);
CREATE INDEX event_category ON event USING gin (categories);

CREATE TABLE event_mention (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id       uuid REFERENCES event(id) ON DELETE CASCADE,

    collector      text NOT NULL,
    external_id    text NOT NULL,
    content_hash   text NOT NULL,
    event_index    integer NOT NULL DEFAULT 0,
    source_name    text NOT NULL,
    source_url     text,
    published_date timestamptz,
    raw            jsonb NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),

    UNIQUE (collector, external_id, content_hash, event_index)
);

CREATE INDEX event_mention_event ON event_mention (event_id);

CREATE TABLE geocode_cache (
    query         text PRIMARY KEY,
    geom          geography(Point, 4326),
    resolved_name text,
    provider      text,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE IF EXISTS geocode_cache;
DROP TABLE IF EXISTS event_mention;
DROP TABLE IF EXISTS event;
