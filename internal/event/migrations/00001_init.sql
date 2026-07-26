-- The event store: the product.
--
-- Read-heavy, serves every map and filter query, kept forever.
--
-- The load-bearing decision here is that event and event_mention live in the
-- same database and are never split: resolving whether two articles describe
-- one happening is join-heavy and transactional across both, and separating
-- them would turn every merge into a distributed transaction.

-- +goose Up

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- A canonical happening: the thing a pin on the map represents.
CREATE TABLE event (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title                text NOT NULL,
    start_time           timestamptz,
    end_time             timestamptz,

    -- exact | rough | date_only. Gates how times may be compared: a date_only
    -- event compared on the hour splits one happening into several.
    start_time_precision text,

    -- single_instance | multi_day_continuous | recurring
    duration_type        text,

    location_text        text,
    geom                 geography(Point, 4326),

    categories           text[] NOT NULL DEFAULT '{}',
    tags                 text[] NOT NULL DEFAULT '{}',
    organizer            text,
    mood                 text,
    is_family_friendly   boolean,

    -- confirmed | cancelled | past
    status               text NOT NULL DEFAULT 'confirmed',

    mention_count        integer NOT NULL DEFAULT 0,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

-- The map asks for "events in this box, in this time window" - both halves need
-- an index or the query degrades into a scan as the archive grows.
CREATE INDEX event_geom     ON event USING gist (geom);
CREATE INDEX event_window   ON event (start_time, end_time);
CREATE INDEX event_title_tr ON event USING gin (title gin_trgm_ops);
CREATE INDEX event_category ON event USING gin (categories);

-- One row per (document, extracted event). Two articles about one concert
-- produce two mentions pointing at one event, which is what lets the UI show
-- "reported by" without duplicating the pin.
--
-- Provenance is denormalized on purpose: source_name and source_url live here
-- rather than being joined from the collection store, so rendering an event
-- never crosses a database boundary.
CREATE TABLE event_mention (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id       uuid REFERENCES event(id) ON DELETE CASCADE,

    collector      text NOT NULL,
    external_id    text NOT NULL,
    content_hash   text NOT NULL,
    source_name    text NOT NULL,
    source_url     text,
    published_date timestamptz,

    -- The InferredEvent exactly as extracted, so a bad merge can be undone
    -- without re-running the model.
    raw            jsonb NOT NULL,

    created_at     timestamptz NOT NULL DEFAULT now(),

    -- A collector re-sending the same unchanged document cannot create a second
    -- mention. This is what makes at-least-once delivery from the broker safe.
    UNIQUE (collector, external_id, content_hash)
);

CREATE INDEX event_mention_event ON event_mention (event_id);

-- Free-text locations are not a usable matching key: "Sala Fittke" and "Sala
-- Fittke, Trieste" must collapse to one point before dedup can compare them.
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
