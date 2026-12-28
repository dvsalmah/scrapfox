package model_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/dvsalmah/scrapfox/internal/model"
)

func TestGoldenRoundTrip(t *testing.T) {
	files, err := filepath.Glob("../../testdata/golden/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("tidak ada file golden di testdata/golden/")
	}

	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}

			// Tolak field yang tidak ada di struct, supaya typo di golden ketahuan.
			dec := json.NewDecoder(bytes.NewReader(raw))
			dec.DisallowUnknownFields()
			var result model.ScanResult
			if err := dec.Decode(&result); err != nil {
				t.Fatalf("decode gagal: %v", err)
			}

			out, err := json.Marshal(result)
			if err != nil {
				t.Fatalf("marshal gagal: %v", err)
			}

			// Bandingkan sebagai map supaya urutan key tidak mengganggu.
			// Field yang hilang di golden akan muncul sebagai null di hasil marshal, dan tes gagal.
			var want, got any
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(want, got) {
				t.Errorf("bentuk JSON tidak sama dengan golden\nwant: %s\ngot:  %s",
					pretty(want), pretty(got))
			}
		})
	}
}

func pretty(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}