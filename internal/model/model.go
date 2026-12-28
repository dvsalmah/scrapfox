package model

// SchemaVersion dinaikkan jika ada perubahan yang memutus kompatibilitas JSON.
const SchemaVersion = "1"

// ScanResult adalah kontrak utama antara core dan output.
// Field yang tidak dijalankan bernilai null, bukan dihilangkan,
// supaya bentuk JSON selalu sama untuk konsumen CI.
type ScanResult struct {
	SchemaVersion string          `json:"schema_version"`
	ToolVersion   string          `json:"tool_version"`
	Target        string          `json:"target"`
	Score         *int            `json:"score"`           // null jika command bukan `scan`
	Breakdown     *ScoreBreakdown `json:"score_breakdown"` // null jika command bukan `scan`
	Tokens        *TokenReport    `json:"tokens"`          // null jika hanya `assets`
	Assets        *AssetReport    `json:"assets"`          // null jika hanya `tokens`
	Summary       Summary         `json:"summary"`
	Warnings      []string        `json:"warnings"` // config tidak valid, pola dinamis, dll.
}

type Summary struct {
	TokenViolations  int   `json:"token_violations"`
	UnusedFiles      int   `json:"unused_files"`
	PossiblyUnused   int   `json:"possibly_unused_files"`
	OversizedFiles   int   `json:"oversized_files"`
	ReclaimableBytes int64 `json:"reclaimable_bytes"` // unused + oversized, tanpa dobel hitung
}

// ScoreBreakdown menampilkan asal setiap poin pengurangan agar skor bisa diaudit.
type ScoreBreakdown struct {
	Base             int `json:"base"`              // selalu 100
	TokenPenalty     int `json:"token_penalty"`     // maks 40
	UnusedPenalty    int `json:"unused_penalty"`    // maks 30
	OversizedPenalty int `json:"oversized_penalty"` // maks 30
}

// --- tokens ---

type TokenKind string

const (
	KindColor   TokenKind = "color"
	KindSpacing TokenKind = "spacing"
)

type TokenReport struct {
	Threshold  float64          `json:"threshold"` // ΔE, hanya berlaku untuk kind color
	Violations []TokenViolation `json:"violations"`
}

// TokenViolation dihitung untuk setiap nilai hardcoded, dengan atau tanpa saran.
// Suggestion hanya terisi jika ΔE <= threshold (warna) atau ada nilai identik (spacing).
type TokenViolation struct {
	File       string      `json:"file"`
	Line       int         `json:"line"`
	Column     int         `json:"column"`
	Kind       TokenKind   `json:"kind"`
	Value      string      `json:"value"`      // contoh: "#3b82f6" atau "15px"
	Suggestion *Suggestion `json:"suggestion"` // null jika tidak ada saran
}

type Suggestion struct {
	Token      string      `json:"token"`       // contoh: "--color-primary"
	TokenValue string      `json:"token_value"` // contoh: "#2563eb"
	DeltaE     *float64    `json:"delta_e"`     // null untuk kind spacing
	Equivalent *Equivalent `json:"equivalent"`  // null jika tidak ada padanan bawaan
}

// Equivalent adalah padanan dari palet atau utility bawaan framework.
type Equivalent struct {
	Source string `json:"source"` // contoh: "tailwind-v3", "tailwind-v4"
	Name   string `json:"name"`   // contoh: "blue-500" atau "p-4"
	Value  string `json:"value"`  // contoh: "#3b82f6" atau "1rem"
}

// --- assets ---

type AssetReport struct {
	Dir            string       `json:"dir"`
	MaxSize        int64        `json:"max_size"`
	Unused         []Asset      `json:"unused"`
	PossiblyUnused []Asset      `json:"possibly_unused"`
	Oversized      []Asset      `json:"oversized"`
	Pruned         *PruneResult `json:"pruned"` // null jika --prune tidak dipakai
}

// Asset bisa muncul di Oversized sekaligus di Unused. Itu disengaja.
type Asset struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	Reason string `json:"reason"` // contoh: "no static reference", "dynamic pattern: /img/${name}.png"
}

type PruneResult struct {
	TrashDir string `json:"trash_dir"` // contoh: ".scrapfox/trash/2026-12-27T10-00-00"
	Files    int    `json:"files"`
	Bytes    int64  `json:"bytes"`
}
