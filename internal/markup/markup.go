// Package markup turns whatever notation a source speaks into text worth
// sending to a model.
//
// Each entry point names the input it accepts. FromHTML is the only one so far
// because HTML is what most sources return - RSS and Atom bodies, Mastodon
// statuses, scraped pages, newsletters, and most CMS APIs. Sources that already
// speak markdown, such as Reddit and Discord, need nothing from here, and one
// that carries its own scheme, such as Telegram's entity offsets, would get its
// own function rather than a shared abstraction: the inputs have nothing in
// common, only the output does.
//
// On why markdown and not plain text: the tempting extremes are both wrong. Raw
// HTML carries around 15% markup overhead plus inline styling that means
// nothing, while flattening to bare text throws away real signal. Measured on
// one municipal corpus, a third of descriptions used bold, and in multi-event
// articles it was bold that marked where one happening ended and the next
// began. Markdown keeps that structure in a notation models read fluently, at
// essentially the token cost of plain text.
package markup

import (
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Format string

const (
	Markdown Format = "markdown"
	Text     Format = "text"
)

func ParseFormat(s string) (Format, error) {
	switch Format(strings.TrimSpace(strings.ToLower(s))) {
	case Markdown:
		return Markdown, nil
	case Text:
		return Text, nil
	default:
		return "", fmt.Errorf("unknown format %q (want markdown or text)", s)
	}
}

var (
	spaceRe      = regexp.MustCompile(`[ \t]+`)
	spaceAtEdge  = regexp.MustCompile(`[ \t]*\n[ \t]*`)
	blankLinesRe = regexp.MustCompile(`\n{3,}`)
)

func FromHTML(fragment string, format Format) string {
	if strings.TrimSpace(fragment) == "" {
		return ""
	}

	doc, err := html.Parse(strings.NewReader(fragment))
	if err != nil {
		// The parser is lenient enough that this is near-unreachable, but a
		// malformed description should degrade rather than lose the document.
		return normalize(stripTags(fragment))
	}

	c := &converter{format: format}
	c.walk(doc)
	return normalize(c.b.String())
}

type listCtx struct {
	ordered bool
	item    int
}

type converter struct {
	b      strings.Builder
	format Format
	lists  []listCtx
}

func (c *converter) markdown() bool { return c.format == Markdown }

func (c *converter) children(n *html.Node) {
	for ch := n.FirstChild; ch != nil; ch = ch.NextSibling {
		c.walk(ch)
	}
}

// block requests a paragraph break. Runs of them collapse in normalize, so
// callers can ask freely without tracking what came before.
func (c *converter) block() { c.b.WriteString("\n\n") }

func (c *converter) line() { c.b.WriteString("\n") }

func (c *converter) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		c.writeText(n.Data)
		return
	case html.ElementNode:
		c.element(n)
		return
	default:
		c.children(n)
	}
}

func (c *converter) writeText(s string) {
	// Source line breaks inside HTML are not content; only tags create breaks.
	s = strings.NewReplacer(" ", " ", "\n", " ", "\r", " ", "\t", " ").Replace(s)
	c.b.WriteString(s)
}

func (c *converter) element(n *html.Node) {
	switch n.DataAtom {
	case atom.Script, atom.Style, atom.Noscript, atom.Head, atom.Img, atom.Svg:
		return

	case atom.Br:
		c.line()

	case atom.Hr:
		c.block()

	case atom.P, atom.Div, atom.Blockquote, atom.Section, atom.Article,
		atom.Figure, atom.Figcaption, atom.Header, atom.Footer, atom.Pre:
		c.block()
		c.children(n)
		c.block()

	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		c.block()
		if c.markdown() {
			c.b.WriteString(strings.Repeat("#", headingLevel(n.DataAtom)))
			c.b.WriteByte(' ')
		}
		c.children(n)
		c.block()

	case atom.Strong, atom.B:
		c.emphasize(n, "**")

	case atom.Em, atom.I:
		c.emphasize(n, "*")

	case atom.Ul, atom.Ol:
		c.block()
		c.lists = append(c.lists, listCtx{ordered: n.DataAtom == atom.Ol})
		c.children(n)
		c.lists = c.lists[:len(c.lists)-1]
		c.block()

	case atom.Li:
		c.listItem(n)

	case atom.A:
		c.link(n)

	case atom.Tr:
		c.line()
		c.children(n)

	case atom.Td, atom.Th:
		// Without an explicit separator adjacent cells run together, which is
		// how "10 Luglio" and "Piazza Verdi" become one unreadable token.
		if prevCell(n) {
			c.b.WriteString(" | ")
		}
		c.children(n)

	case atom.Table, atom.Tbody, atom.Thead:
		c.block()
		c.children(n)
		c.block()

	default:
		// span, u, font, and anything unrecognized: transparent.
		c.children(n)
	}
}

// inline renders a subtree to a trimmed string, so emphasis markers can be
// placed tight against the text and skipped when there is nothing to mark.
func (c *converter) inline(n *html.Node) string {
	sub := &converter{format: c.format, lists: c.lists}
	sub.children(n)
	return strings.TrimSpace(spaceRe.ReplaceAllString(sub.b.String(), " "))
}

func (c *converter) emphasize(n *html.Node, marker string) {
	sub := &converter{format: c.format, lists: c.lists}
	sub.children(n)
	raw := spaceRe.ReplaceAllString(sub.b.String(), " ")

	inner := strings.TrimSpace(raw)
	if inner == "" {
		return
	}
	if !c.markdown() {
		c.b.WriteString(raw)
		return
	}

	lead := raw[:strings.Index(raw, inner)]
	trail := raw[strings.Index(raw, inner)+len(inner):]

	c.b.WriteString(lead)
	c.b.WriteString(marker)
	c.b.WriteString(inner)
	c.b.WriteString(marker)
	c.b.WriteString(trail)
}

func (c *converter) listItem(n *html.Node) {
	c.line()

	if c.markdown() {
		depth := len(c.lists) - 1
		if depth < 0 {
			depth = 0
		}
		c.b.WriteString(strings.Repeat("  ", depth))

		if len(c.lists) > 0 && c.lists[len(c.lists)-1].ordered {
			c.lists[len(c.lists)-1].item++
			fmt.Fprintf(&c.b, "%d. ", c.lists[len(c.lists)-1].item)
		} else {
			c.b.WriteString("- ")
		}
	}

	c.children(n)
}

func (c *converter) link(n *html.Node) {
	text := c.inline(n)
	href := strings.TrimSpace(attr(n, "href"))

	if text == "" {
		return
	}
	// A bare url as its own anchor text is common in this corpus; wrapping it
	// would only double the tokens.
	if !c.markdown() || href == "" || strings.HasPrefix(href, "#") ||
		strings.HasPrefix(strings.ToLower(href), "javascript:") ||
		strings.Contains(text, href) || strings.Contains(href, text) {
		c.b.WriteString(text)
		return
	}
	fmt.Fprintf(&c.b, "[%s](%s)", text, href)
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func prevCell(n *html.Node) bool {
	for s := n.PrevSibling; s != nil; s = s.PrevSibling {
		if s.Type == html.ElementNode && (s.DataAtom == atom.Td || s.DataAtom == atom.Th) {
			return true
		}
	}
	return false
}

func headingLevel(a atom.Atom) int {
	switch a {
	case atom.H1:
		return 1
	case atom.H2:
		return 2
	case atom.H3:
		return 3
	case atom.H4:
		return 4
	case atom.H5:
		return 5
	default:
		return 6
	}
}

func normalize(s string) string {
	s = spaceRe.ReplaceAllString(s, " ")
	s = spaceAtEdge.ReplaceAllString(s, "\n")
	s = blankLinesRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// stripTags is the fallback for a fragment the parser rejects outright.
func stripTags(s string) string {
	s = regexp.MustCompile(`(?i)<(br\s*/?|/p|/div|/li|/tr|/td|/h[1-6])\s*>`).ReplaceAllString(s, "\n")
	s = regexp.MustCompile(`(?s)<[^>]*>`).ReplaceAllString(s, "")
	return html.UnescapeString(s)
}
