package fvgcomune

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"vita/internal/markup"
)

// The hash covers the source fields that feed the built text, and nothing else.
//
// Hashing the whole article would report edits constantly: the payload carries
// editorial ordering, and display flags like event_1 and event_month_1 that flip
// on their own as a date approaches. Hashing the rendered text instead would
// conflate "the comune edited this" with "we changed our own formatting".
//
// Keep these in step with buildEventText and buildContentText - a field that can
// change what the model reads belongs here.
const fieldSep = "\x1f"

func hashText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func eventSourceHash(a eventArticle) string {
	return hashText(strings.Join([]string{
		a.Title, a.Intro, a.Description,
		a.EventLocation, a.StartEventDate, a.EndEventDate,
	}, fieldSep))
}

func contentSourceHash(a contentArticle) string {
	return hashText(strings.Join([]string{
		a.Title, a.Intro, a.Description,
	}, fieldSep))
}

// normalizeDate converts the portal's "2006-01-02 15:04:05" stamps to ISO8601
// so the analyzer can resolve relative dates like "domani" against them.
func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02T15:04:05")
		}
	}
	return s
}

func buildEventText(a eventArticle) string {
	var b strings.Builder

	b.WriteString(a.Title)
	if loc := strings.TrimSpace(a.EventLocation); loc != "" {
		fmt.Fprintf(&b, "\nLuogo: %s", loc)
	}
	if start := normalizeDate(a.StartEventDate); start != "" {
		fmt.Fprintf(&b, "\nInizio: %s", start)
	}
	if end := normalizeDate(a.EndEventDate); end != "" {
		fmt.Fprintf(&b, "\nFine: %s", end)
	}
	if intro := markup.FromHTML(a.Intro, markup.Markdown); intro != "" {
		b.WriteString("\n\n")
		b.WriteString(intro)
	}
	if desc := markup.FromHTML(a.Description, markup.Markdown); desc != "" {
		b.WriteString("\n\n")
		b.WriteString(desc)
	}

	return strings.TrimSpace(b.String())
}

func buildContentText(a contentArticle) string {
	var b strings.Builder

	b.WriteString(a.Title)
	if intro := markup.FromHTML(a.Intro, markup.Markdown); intro != "" {
		b.WriteString("\n\n")
		b.WriteString(intro)
	}
	if desc := markup.FromHTML(a.Description, markup.Markdown); desc != "" {
		b.WriteString("\n\n")
		b.WriteString(desc)
	}

	return strings.TrimSpace(b.String())
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
