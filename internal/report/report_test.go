package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/dvsalmah/scrapfox/internal/model"
)

func TestWriteJSON(t *testing.T) {
	t.Run("nil result returns error", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteJSON(&buf, nil); err == nil {
			t.Fatal("expected error for nil ScanResult")
		}
	})

	t.Run("normalizes nil slices to empty arrays and preserves null fields", func(t *testing.T) {
		res := &model.ScanResult{
			SchemaVersion: model.SchemaVersion,
			ToolVersion:   "0.1.0",
			Target:        ".",
			Tokens: &model.TokenReport{
				Threshold: 2.3,
			},
		}

		var buf bytes.Buffer
		if err := WriteJSON(&buf, res); err != nil {
			t.Fatalf("WriteJSON failed: %v", err)
		}

		raw := buf.String()
		if !strings.Contains(raw, `"warnings": []`) {
			t.Fatalf("expected warnings to be [], got:\n%s", raw)
		}
		if !strings.Contains(raw, `"violations": []`) {
			t.Fatalf("expected violations to be [], got:\n%s", raw)
		}
		if !strings.Contains(raw, `"score": null`) {
			t.Fatalf("expected score to be null, got:\n%s", raw)
		}
		if !strings.Contains(raw, `"assets": null`) {
			t.Fatalf("expected assets to be null, got:\n%s", raw)
		}

		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		var decoded model.ScanResult
		if err := dec.Decode(&decoded); err != nil {
			t.Fatalf("roundtrip decode failed: %v", err)
		}
	})
}

func TestWriteText(t *testing.T) {
	deltaE := 1.9
	score := 88
	res := &model.ScanResult{
		SchemaVersion: model.SchemaVersion,
		ToolVersion:   "0.1.0",
		Target:        "./testdata/fixture-react",
		Score:         &score,
		Breakdown: &model.ScoreBreakdown{
			Base:             100,
			TokenPenalty:     6,
			UnusedPenalty:    3,
			OversizedPenalty: 3,
		},
		Tokens: &model.TokenReport{
			Threshold: 2.3,
			Violations: []model.TokenViolation{
				{
					File:   "src/Button.tsx",
					Line:   12,
					Column: 18,
					Kind:   model.KindColor,
					Value:  "#3b82f6",
					Suggestion: &model.Suggestion{
						Token:      "--color-primary",
						TokenValue: "#2563eb",
						DeltaE:     &deltaE,
						Equivalent: &model.Equivalent{
							Source: "tailwind-v3",
							Name:   "blue-500",
							Value:  "#3b82f6",
						},
					},
				},
			},
		},
		Assets: &model.AssetReport{
			Dir:     "public",
			MaxSize: 200 * 1024,
			Unused: []model.Asset{
				{Path: "public/old.png", Bytes: 10240, Reason: "no static reference"},
			},
			PossiblyUnused: []model.Asset{
				{Path: "public/img/a.png", Bytes: 2048, Reason: "dynamic pattern: /img/${name}.png"},
			},
			Oversized: []model.Asset{
				{Path: "public/hero.png", Bytes: 300 * 1024, Reason: "exceeds 200.0 KB"},
			},
		},
		Summary: model.Summary{
			TokenViolations:  1,
			UnusedFiles:      1,
			PossiblyUnused:   1,
			OversizedFiles:   1,
			ReclaimableBytes: 310 * 1024,
		},
		Warnings: []string{"pola dinamis terdeteksi di src/App.tsx"},
	}

	t.Run("noColor disables ANSI sequences", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteText(&buf, res, true); err != nil {
			t.Fatalf("WriteText failed: %v", err)
		}
		out := buf.String()
		if strings.Contains(out, "\x1b[") {
			t.Fatalf("expected no ANSI escape sequences with noColor=true, got:\n%s", out)
		}
		for _, want := range []string{
			"scrapfox 0.1.0",
			"88/100",
			"src/Button.tsx:12:18",
			"--color-primary",
			"public/old.png",
			"public/hero.png",
			"pola dinamis terdeteksi",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("expected output to contain %q, got:\n%s", want, out)
			}
		}
	})

	t.Run("nil result returns error", func(t *testing.T) {
		var buf bytes.Buffer
		if err := WriteText(&buf, nil, true); err == nil {
			t.Fatal("expected error for nil ScanResult")
		}
	})
}
