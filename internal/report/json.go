package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/dvsalmah/scrapfox/internal/model"
)

// WriteJSON menulis ScanResult sebagai JSON terformat.
// Slice yang bernilai nil dinormalisasi menjadi slice kosong agar diserialisasi sebagai [].
func WriteJSON(w io.Writer, res *model.ScanResult) error {
	if res == nil {
		return errors.New("hasil scan tidak boleh nil")
	}

	normalized := normalizeResult(res)

	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(normalized); err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	return nil
}

func normalizeResult(res *model.ScanResult) model.ScanResult {
	out := *res
	if out.Warnings == nil {
		out.Warnings = make([]string, 0)
	}
	if out.Tokens != nil {
		tr := *out.Tokens
		if tr.Violations == nil {
			tr.Violations = make([]model.TokenViolation, 0)
		}
		out.Tokens = &tr
	}
	if out.Assets != nil {
		ar := *out.Assets
		if ar.Unused == nil {
			ar.Unused = make([]model.Asset, 0)
		}
		if ar.PossiblyUnused == nil {
			ar.PossiblyUnused = make([]model.Asset, 0)
		}
		if ar.Oversized == nil {
			ar.Oversized = make([]model.Asset, 0)
		}
		out.Assets = &ar
	}
	return out
}
