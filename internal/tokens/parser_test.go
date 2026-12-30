package tokens

import (
	"testing"

	"github.com/dvsalmah/scrapfox/internal/model"
)

func TestParseCSS(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "root dengan warna hex dan rgb",
			input: `:root { --primary: #2563eb; --accent: rgb(59, 130, 246); }`,
			want: []Token{
				{Name: "--primary", Value: "#2563eb", Kind: model.KindColor},
				{Name: "--accent", Value: "rgb(59, 130, 246)", Kind: model.KindColor},
			},
		},
		{
			name:  "theme dengan spacing rem dan px",
			input: `@theme { --spacing-4: 1rem; --spacing-md: 16px; }`,
			want: []Token{
				{Name: "--spacing-4", Value: "1rem", Kind: model.KindSpacing},
				{Name: "--spacing-md", Value: "16px", Kind: model.KindSpacing},
			},
		},
		{
			name:  "komentar CSS diabaikan",
			input: `:root { /* --fake: #000; */ }`,
			want:  []Token{},
		},
		{
			name:  "properti non-target di-skip",
			input: `:root { --font-sans: Inter; --hue: hsl(120, 100%, 50%); }`,
			want:  []Token{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseCSS(tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("jumlah token = %d, ingin %d (%v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("token[%d] = %+v, ingin %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
