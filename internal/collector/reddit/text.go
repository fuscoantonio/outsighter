package reddit

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"outsighter/internal/markup"
)

const fieldSep = "\x1f"

func hashText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sourceHash(item entry) string {
	return hashText(strings.Join([]string{item.Title, item.Content}, fieldSep))
}

func externalID(subreddit, id string) string {
	return subreddit + ":" + strings.TrimPrefix(id, "t3_")
}

func buildText(item entry) string {
	var b strings.Builder

	if title := strings.TrimSpace(item.Title); title != "" {
		b.WriteString(title)
		b.WriteString("\n\n")
	}
	if author := strings.TrimSpace(item.Author.Name); author != "" {
		b.WriteString("Posted by ")
		b.WriteString(author)
		b.WriteString("\n\n")
	}
	if body := strings.TrimSpace(markup.FromHTML(item.Content, markup.Text)); body != "" {
		b.WriteString(body)
	}

	return strings.TrimSpace(b.String())
}
