package fvgcomune

import (
	"testing"
	"time"
)

// The portal prints wall clock with no offset, so these cases are the whole
// reason normalizeDate takes a location: the same string is a different instant
// depending on the zone it is read in.
func TestNormalizeDate(t *testing.T) {
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("loading Europe/Rome: %v", err)
	}

	cases := []struct {
		name string
		in   string
		loc  *time.Location
		want string
	}{
		{
			name: "summer stamp carries CEST",
			in:   "2026-07-27 17:13:00",
			loc:  rome,
			want: "2026-07-27T17:13:00+02:00",
		},
		{
			// Same source, same layout, different offset: hardcoding +02:00
			// instead of loading the zone would be wrong for half the year.
			name: "winter stamp carries CET",
			in:   "2026-01-15 17:13:00",
			loc:  rome,
			want: "2026-01-15T17:13:00+01:00",
		},
		{
			// The events feed dates every event at midnight. Read as UTC this
			// becomes 22:00 the previous day, which renders as the wrong
			// calendar day - the most visible form of the bug.
			name: "midnight keeps its calendar day",
			in:   "2026-07-24 00:00:00",
			loc:  rome,
			want: "2026-07-24T00:00:00+02:00",
		},
		{
			name: "T separator",
			in:   "2026-07-27T17:07:10",
			loc:  rome,
			want: "2026-07-27T17:07:10+02:00",
		},
		{
			name: "date only",
			in:   "2026-07-24",
			loc:  rome,
			want: "2026-07-24T00:00:00+02:00",
		},
		{
			name: "empty stays empty",
			in:   "",
			loc:  rome,
			want: "",
		},
		{
			// Unparseable input is passed through rather than dropped, so a
			// format change shows up as odd data instead of missing documents.
			name: "unparseable passes through",
			in:   "not a date",
			loc:  rome,
			want: "not a date",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeDate(tc.in, tc.loc); got != tc.want {
				t.Errorf("normalizeDate(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// A midnight stamp read in Rome and the same stamp read as UTC are two hours
// apart, which is what makes the date-only case land on the wrong day.
func TestNormalizeDateInstantDiffersFromUTC(t *testing.T) {
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatalf("loading Europe/Rome: %v", err)
	}

	const stamp = "2026-07-24 00:00:00"

	inRome, err := time.Parse(time.RFC3339, normalizeDate(stamp, rome))
	if err != nil {
		t.Fatalf("parsing Rome result: %v", err)
	}
	inUTC, err := time.Parse(time.RFC3339, normalizeDate(stamp, time.UTC))
	if err != nil {
		t.Fatalf("parsing UTC result: %v", err)
	}

	if diff := inUTC.Sub(inRome); diff != 2*time.Hour {
		t.Errorf("UTC reading is %v from the Rome reading, want 2h", diff)
	}
	if day := inRome.UTC().Day(); day != 23 {
		t.Errorf("Rome midnight is UTC day %d, want 23 - the day that must not leak to the frontend", day)
	}
}
