package assets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSize(t *testing.T) {
	tests := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{in: "200KB", want: 200 * 1024},
		{in: "200kb", want: 200 * 1024},
		{in: "1MB", want: 1024 * 1024},
		{in: "512B", want: 512},
		{in: "1024", want: 1024},
		{in: "", wantErr: true},
		{in: "-5KB", wantErr: true},
		{in: "abc", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParseSize(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseSize(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if !tc.wantErr && got != tc.want {
			t.Errorf("ParseSize(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestMatchGlob(t *testing.T) {
	tests := []struct {
		pattern string
		target  string
		want    bool
	}{
		{"public/favicon.ico", "public/favicon.ico", true},
		{"public/icons/*", "public/icons/a.svg", true},
		{"public/icons/*", "public/icons/sub/a.svg", false},
		{"public/icons/**", "public/icons/sub/a.svg", true},
		{"**/*.webp", "src/assets/hero.webp", true},
		{"**/*.webp", "src/assets/hero.png", false},
	}

	for _, tc := range tests {
		if got := MatchGlob(tc.pattern, tc.target); got != tc.want {
			t.Errorf("MatchGlob(%q, %q) = %v, want %v", tc.pattern, tc.target, got, tc.want)
		}
	}
}

func TestScan(t *testing.T) {
	t.Run("classifies used, unused, possibly unused, oversized and avoids double count", func(t *testing.T) {
		root := t.TempDir()

		writeTestFile(t, root, "src/App.tsx", `
			export function App() {
				const icon = "/img/" + "dyn.png";
				const dyn = `+"`/img/${name}.png`"+`;
				return <img src="/logo.png" />;
			}
		`)
		writeTestFile(t, root, "src/style.css", `
			.hero { background-image: url('../assets/bg.jpg'); }
		`)

		// Used (static)
		writeSizedFile(t, root, "public/logo.png", 1024)
		writeSizedFile(t, root, "src/assets/bg.jpg", 2048)

		// Possibly unused (dynamic pattern `/img/${name}.png`)
		writeSizedFile(t, root, "public/img/avatar.png", 4096)

		// Unused AND oversized (> 10KB threshold in test) -> must only count once in ReclaimableBytes
		writeSizedFile(t, root, "public/unused-big.png", 15*1024)

		// Used AND oversized
		writeSizedFile(t, root, "public/hero-big.webp", 12*1024)
		writeTestFile(t, root, "src/Hero.tsx", `export const Hero = () => <img src="/hero-big.webp" />;`)

		// Ignored via --ignore
		writeSizedFile(t, root, "public/ignored/skip.png", 50*1024)

		// Ignored via default dir (node_modules)
		writeSizedFile(t, root, "node_modules/pkg/icon.png", 50*1024)

		res, err := Scan(root, Options{
			MaxSize: 10 * 1024,
			Ignore:  []string{"public/ignored/**"},
		})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}

		if res.Summary.UnusedFiles != 1 {
			t.Errorf("UnusedFiles = %d, want 1 (%+v)", res.Summary.UnusedFiles, res.Report.Unused)
		}
		if res.Summary.PossiblyUnused != 1 {
			t.Errorf("PossiblyUnused = %d, want 1 (%+v)", res.Summary.PossiblyUnused, res.Report.PossiblyUnused)
		}
		if res.Summary.OversizedFiles != 2 {
			t.Errorf("OversizedFiles = %d, want 2 (%+v)", res.Summary.OversizedFiles, res.Report.Oversized)
		}

		wantReclaimable := int64(15*1024 + 12*1024)
		if res.Summary.ReclaimableBytes != wantReclaimable {
			t.Errorf("ReclaimableBytes = %d, want %d", res.Summary.ReclaimableBytes, wantReclaimable)
		}
	})

	t.Run("invalid scrapfox.config.json returns error", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "scrapfox.config.json", `{invalid json}`)
		if _, err := Scan(root, Options{}); err == nil {
			t.Fatal("expected error for invalid scrapfox.config.json")
		}
	})

	t.Run("valid scrapfox.config.json ignores listed globs", func(t *testing.T) {
		root := t.TempDir()
		writeTestFile(t, root, "scrapfox.config.json", `{"ignore": ["public/favicon.ico"]}`)
		writeSizedFile(t, root, "public/favicon.ico", 512)

		res, err := Scan(root, Options{})
		if err != nil {
			t.Fatalf("Scan failed: %v", err)
		}
		if res.Summary.UnusedFiles != 0 {
			t.Errorf("expected 0 unused files, got %d", res.Summary.UnusedFiles)
		}
	})
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeSizedFile(t *testing.T, root, rel string, size int) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
