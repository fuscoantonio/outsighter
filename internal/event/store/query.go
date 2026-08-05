package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const defaultLimit = 500

type Source struct {
	Name          string     `json:"sourceName"`
	URL           *string    `json:"sourceUrl"`
	PublishedDate *time.Time `json:"publishedDate"`
}

type Event struct {
	ID                 string     `json:"id"`
	Title              string     `json:"title"`
	Subtitle           *string    `json:"subtitle"`
	StartTime          *time.Time `json:"startTime"`
	EndTime            *time.Time `json:"endTime"`
	StartTimePrecision *string    `json:"startTimePrecision"`
	DurationType       *string    `json:"durationType"`
	Recurrence         *string    `json:"recurrence"`
	LocationText       *string    `json:"locationText"`
	Point              []float64  `json:"point"`
	Categories         []string   `json:"categories"`
	Tags               []string   `json:"tags"`
	Organizer          *string    `json:"organizer"`
	Mood               *string    `json:"mood"`
	IsFamilyFriendly   *bool      `json:"isFamilyFriendly"`
	MentionCount       int        `json:"mentionCount"`
	Sources            []Source   `json:"sources"`
}

type EventFilter struct {
	From, To   time.Time
	BBox       []float64
	Categories []string
	Limit      int

	HasPoint *bool
}

const selectEvent = `
	SELECT
		e.id, e.title, e.subtitle, e.start_time, e.end_time,
		e.start_time_precision, e.duration_type, e.recurrence, e.location_text,
		ST_X(e.geom::geometry), ST_Y(e.geom::geometry),
		e.categories, e.tags, e.organizer, e.mood, e.is_family_friendly,
		e.mention_count,
		COALESCE(
			json_agg(
				json_build_object(
					'sourceName', m.source_name,
					'sourceUrl', m.source_url,
					'publishedDate', m.published_date
				)
				ORDER BY m.published_date DESC NULLS LAST
			) FILTER (WHERE m.id IS NOT NULL),
			'[]'
		) AS sources
	FROM event e
	LEFT JOIN event_mention m ON m.event_id = e.id`

func (s *Store) Events(ctx context.Context, filter EventFilter) ([]Event, error) {
	var conditions []string
	var args []any

	if !filter.From.IsZero() && !filter.To.IsZero() {
		args = append(args, filter.From, filter.To)
		conditions = append(conditions, fmt.Sprintf(
			`(e.start_time IS NULL OR (e.start_time <= $%d AND COALESCE(e.end_time, e.start_time) >= $%d))`,
			len(args), len(args)-1,
		))
	}

	if filter.HasPoint != nil {
		if *filter.HasPoint {
			conditions = append(conditions, `e.geom IS NOT NULL`)
		} else {
			conditions = append(conditions, `e.geom IS NULL`)
		}
	}

	if len(filter.BBox) == 4 {
		args = append(args, filter.BBox[0], filter.BBox[1], filter.BBox[2], filter.BBox[3])
		conditions = append(conditions, fmt.Sprintf(
			`e.geom && ST_MakeEnvelope($%d, $%d, $%d, $%d, 4326)::geography`,
			len(args)-3, len(args)-2, len(args)-1, len(args),
		))
	}

	if len(filter.Categories) > 0 {
		args = append(args, filter.Categories)
		conditions = append(conditions, fmt.Sprintf(`e.categories && $%d::text[]`, len(args)))
	}

	query := selectEvent
	if len(conditions) > 0 {
		query += "\n\tWHERE " + strings.Join(conditions, "\n\t  AND ")
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	args = append(args, limit)
	query += fmt.Sprintf(
		"\n\tGROUP BY e.id\n\tORDER BY e.start_time ASC NULLS LAST, e.title ASC\n\tLIMIT $%d",
		len(args),
	)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	defer rows.Close()

	events := make([]Event, 0, 64)
	for rows.Next() {
		event, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing events: %w", err)
	}
	return events, nil
}

func (s *Store) Event(ctx context.Context, id string) (*Event, error) {
	rows, err := s.pool.Query(ctx, selectEvent+"\n\tWHERE e.id = $1\n\tGROUP BY e.id", id)
	if err != nil {
		return nil, fmt.Errorf("fetching event %s: %w", id, err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("fetching event %s: %w", id, err)
		}
		return nil, nil
	}

	event, err := scanEvent(rows)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row rowScanner) (Event, error) {
	var event Event
	var longitude, latitude *float64
	var sources []byte

	err := row.Scan(
		&event.ID, &event.Title, &event.Subtitle, &event.StartTime, &event.EndTime,
		&event.StartTimePrecision, &event.DurationType, &event.Recurrence, &event.LocationText,
		&longitude, &latitude,
		&event.Categories, &event.Tags, &event.Organizer, &event.Mood,
		&event.IsFamilyFriendly, &event.MentionCount, &sources,
	)
	if err != nil {
		return event, fmt.Errorf("scanning event: %w", err)
	}

	if longitude != nil && latitude != nil {
		event.Point = []float64{*longitude, *latitude}
	}
	if err := json.Unmarshal(sources, &event.Sources); err != nil {
		return event, fmt.Errorf("decoding sources for %s: %w", event.ID, err)
	}

	if event.Categories == nil {
		event.Categories = []string{}
	}
	if event.Tags == nil {
		event.Tags = []string{}
	}
	if event.Sources == nil {
		event.Sources = []Source{}
	}
	return event, nil
}
