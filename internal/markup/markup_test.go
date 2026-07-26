package markup

import "testing"

func TestConvertMarkdown(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "bold marks sub-event headers",
			in:   `<p><strong>10 Luglio 2026, ore 20:00 Piazza XXV Aprile</strong></p><p><strong>Musica:</strong> Echoes</p>`,
			want: "**10 Luglio 2026, ore 20:00 Piazza XXV Aprile**\n\n**Musica:** Echoes",
		},
		{
			name: "adjacent cells stay separated",
			in:   `<table><tr><td>10 Luglio</td><td>Piazza Verdi</td></tr></table>`,
			want: "10 Luglio | Piazza Verdi",
		},
		{
			name: "list structure survives",
			in:   `<ul><li>Concerto</li><li>Mostra</li></ul>`,
			want: "- Concerto\n- Mostra",
		},
		{
			name: "link keeps its target",
			in:   `<p>Vedi <a href="https://pag.comune.trieste.it/">il programma</a></p>`,
			want: "Vedi [il programma](https://pag.comune.trieste.it/)",
		},
		{
			name: "bare url anchor is not doubled",
			in:   `<a href="http://pag.comune.trieste.it/">pag.comune.trieste.it/</a>`,
			want: "pag.comune.trieste.it/",
		},
		{
			name: "inline styling is dropped",
			in:   `<p><span style="color:rgb(51,51,51);">Ingresso libero</span></p>`,
			want: "Ingresso libero",
		},
		{
			name: "entities and nbsp resolve",
			in:   `<p>Musei&nbsp;&amp; mostre</p>`,
			want: "Musei & mostre",
		},
		{
			name: "empty emphasis leaves no markers",
			in:   `<p>Testo <strong> </strong>qui</p>`,
			want: "Testo qui",
		},
		{
			name: "br is a line break, p is a paragraph break",
			in:   `<p>Prima<br>Seconda</p><p>Terza</p>`,
			want: "Prima\nSeconda\n\nTerza",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FromHTML(tt.in, Markdown); got != tt.want {
				t.Errorf("FromHTML(%q)\n got: %q\nwant: %q", tt.in, got, tt.want)
			}
		})
	}
}

// Text mode must keep the same block structure and differ only in the inline
// notation, otherwise a comparison between the two formats measures two things
// at once.
func TestConvertTextDropsMarkersKeepsStructure(t *testing.T) {
	in := `<p><strong>10 Luglio</strong> ore 20:00</p><ul><li>Musica</li><li>Danza</li></ul>`

	if got, want := FromHTML(in, Text), "10 Luglio ore 20:00\n\nMusica\nDanza"; got != want {
		t.Errorf("FromHTML text\n got: %q\nwant: %q", got, want)
	}
	if got, want := FromHTML(in, Markdown), "**10 Luglio** ore 20:00\n\n- Musica\n- Danza"; got != want {
		t.Errorf("FromHTML markdown\n got: %q\nwant: %q", got, want)
	}
}

func TestConvertEmpty(t *testing.T) {
	for _, in := range []string{"", "   ", "<p></p>"} {
		if got := FromHTML(in, Markdown); got != "" {
			t.Errorf("FromHTML(%q) = %q, want empty", in, got)
		}
	}
}

// Whitespace parked inside an emphasis tag is common in these sources; it must
// end up outside the markers rather than vanishing.
func TestEmphasisKeepsSurroundingSpace(t *testing.T) {
	got := FromHTML(`<p><strong>1 Agosto 2026, ore 19:00 </strong>Via del Carpineto 1</p>`, Markdown)
	want := "**1 Agosto 2026, ore 19:00** Via del Carpineto 1"
	if got != want {
		t.Errorf("\n got: %q\nwant: %q", got, want)
	}
}
