package fvgcomune

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"outsighter/internal/markup"
)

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

func normalizeDate(s string, location *time.Location) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, location); err == nil {
			return t.Format(time.RFC3339)
		}
	}
	return s
}

func buildEventText(article eventArticle, location *time.Location) string {
	builder := strings.Builder{}

	builder.WriteString(article.Title)
	if venue := strings.TrimSpace(article.EventLocation); venue != "" {
		fmt.Fprintf(&builder, "\nLuogo: %s", venue)
	}
	if start := normalizeDate(article.StartEventDate, location); start != "" {
		fmt.Fprintf(&builder, "\nInizio: %s", start)
	}
	if end := normalizeDate(article.EndEventDate, location); end != "" {
		fmt.Fprintf(&builder, "\nFine: %s", end)
	}
	if intro := markup.FromHTML(article.Intro, markup.Markdown); intro != "" {
		builder.WriteString("\n\n")
		builder.WriteString(intro)
	}
	if desc := markup.FromHTML(article.Description, markup.Markdown); desc != "" {
		builder.WriteString("\n\n")
		builder.WriteString(desc)
	}

	return strings.TrimSpace(builder.String())
}

func buildContentText(article contentArticle) string {
	builder := strings.Builder{}

	builder.WriteString(article.Title)
	if intro := markup.FromHTML(article.Intro, markup.Markdown); intro != "" {
		builder.WriteString("\n\n")
		builder.WriteString(intro)
	}
	if desc := markup.FromHTML(article.Description, markup.Markdown); desc != "" {
		builder.WriteString("\n\n")
		builder.WriteString(desc)
	}

	return strings.TrimSpace(builder.String())
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
