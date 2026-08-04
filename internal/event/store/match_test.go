package store

import "testing"

// The pairs below are taken verbatim from production, where the same source
// published one event several times over. Anything that stops matching them is
// a regression a synthetic case would not have caught.
func TestTitlesDescribeSameEvent(t *testing.T) {
	cases := []struct {
		name  string
		left  string
		right string
		same  bool
	}{
		{
			name:  "identical",
			left:  "La storia di Souleymane",
			right: "La storia di Souleymane",
			same:  true,
		},
		{
			name:  "curly against straight apostrophe",
			left:  "L'ora di storia: Trieste '900",
			right: "L’ora di storia: Trieste ’900",
			same:  true,
		},
		{
			name:  "series name prefixed on one telling only",
			left:  "Note stellate sulla scia di Van Gogh",
			right: "Il Giardino del Cinema: Note stellate sulla scia di Van Gogh",
			same:  true,
		},
		{
			name:  "one telling adds a suffix",
			left:  "Sottofondo musicale con Paola Pinna",
			right: "Sottofondo musicale con Paola Pinna Live",
			same:  true,
		},
		{
			name:  "trailing detail dropped, and casing differs",
			left:  "Africa 1970-2005. Disegni di Edoardo di Muro. Trieste-Dakar",
			right: "Africa 1970-2005. Disegni di Edoardo Di Muro",
			same:  true,
		},
		{
			name:  "subtitle after a dash",
			left:  "Trieste calling the Boss",
			right: "Trieste calling the Boss - Bound for glory",
			same:  true,
		},
		{
			name:  "same series, different episode",
			left:  "L'ora di storia: Il potere e la fede",
			right: "L'ora di storia: Trieste dal Castello",
			same:  false,
		},
		{
			name:  "unrelated",
			left:  "Amyl & the Sniffers",
			right: "Le città di pianura",
			same:  false,
		},
		{
			name:  "short title must not match by prefix alone",
			left:  "Il maestro",
			right: "Il maestro del tempo perduto",
			same:  false,
		},
		{
			name:  "affix has to stop at a word boundary",
			left:  "Note stellate",
			right: "Note stellated aeroplanes over Trieste",
			same:  false,
		},
		{
			name:  "empty title matches nothing",
			left:  "",
			right: "Le città di pianura",
			same:  false,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			// The relation has to hold whichever way round it is asked.
			for _, pair := range [][2]string{
				{testCase.left, testCase.right},
				{testCase.right, testCase.left},
			} {
				if got := titlesDescribeSameEvent(pair[0], pair[1]); got != testCase.same {
					t.Errorf("titlesDescribeSameEvent(%q, %q) = %v, want %v",
						pair[0], pair[1], got, testCase.same)
				}
			}
		})
	}
}

func TestTitleKey(t *testing.T) {
	cases := []struct {
		title string
		want  string
	}{
		{"L’ora di storia: Trieste ’900", "l ora di storia trieste 900"},
		{"L'ora di storia: Trieste '900", "l ora di storia trieste 900"},
		{"  Doppio   spazio  ", "doppio spazio"},
		{"Africa 1970-2005.", "africa 1970 2005"},
		{"Museo d’Antichità J. J. Winckelmann", "museo d antichità j j winckelmann"},
		{"!!!", ""},
	}

	for _, testCase := range cases {
		if got := titleKey(testCase.title); got != testCase.want {
			t.Errorf("titleKey(%q) = %q, want %q", testCase.title, got, testCase.want)
		}
	}
}
