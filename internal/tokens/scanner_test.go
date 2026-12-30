package tokens

import (
	"testing"

	"github.com/dvsalmah/scrapfox/internal/model"
)

func TestScanFile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		content string
		want    []Match
	}{
		{
			name:    "tailwind arbitrary color dan spacing di tsx",
			path:    "src/Button.tsx",
			content: `export function Button() { return <div className="bg-[#3b82f6] p-[15px]" />; }`,
			want: []Match{
				{File: "src/Button.tsx", Line: 1, Col: 55, Value: "#3b82f6", Kind: model.KindColor},
				{File: "src/Button.tsx", Line: 1, Col: 67, Value: "15px", Kind: model.KindSpacing},
			},
		},
		{
			name: "css biasa rgb dan rem",
			path: "src/app.css",
			content: `.card {
  color: rgb(59, 130, 246);
  padding: 1.5rem;
}`,
			want: []Match{
				{File: "src/app.css", Line: 2, Col: 10, Value: "rgb(59, 130, 246)", Kind: model.KindColor},
				{File: "src/app.css", Line: 3, Col: 12, Value: "1.5rem", Kind: model.KindSpacing},
			},
		},
		{
			name: "komentar dan definisi token diabaikan",
			path: "src/theme.css",
			content: `// color: #ff0000;
/* padding: 20px; */
--color-primary: #2563eb;`,
			want: []Match{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := scanFile(tc.path, tc.content)
			if len(got) != len(tc.want) {
				t.Fatalf("jumlah match = %d, ingin %d (%+v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Errorf("match[%d] = %+v, ingin %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
