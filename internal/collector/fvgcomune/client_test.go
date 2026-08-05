package fvgcomune

import "testing"

func TestAbsoluteURL(t *testing.T) {
	api := newClient("https://www.comune.trieste.it/", "032006", "it", 0, 0)

	cases := []struct{ name, path, want string }{
		{
			name: "the api returns paths relative to the language root",
			path: "/vivere-il-comune-227106/eventi-227108/lora-di-storia-325904",
			want: "https://www.comune.trieste.it/it/vivere-il-comune-227106/eventi-227108/lora-di-storia-325904",
		},
		{
			name: "a path without a leading slash",
			path: "novita-227102/comunicati-227104/qualcosa-1",
			want: "https://www.comune.trieste.it/it/novita-227102/comunicati-227104/qualcosa-1",
		},
		{
			name: "an absolute url is left alone",
			path: "https://example.org/altrove",
			want: "https://example.org/altrove",
		},
		{
			name: "an empty path falls back to the site",
			path: "",
			want: "https://www.comune.trieste.it",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := api.absoluteURL(testCase.path); got != testCase.want {
				t.Errorf("absoluteURL(%q) = %q, want %q", testCase.path, got, testCase.want)
			}
		})
	}
}
