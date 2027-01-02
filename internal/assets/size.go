package assets

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	// DefaultMaxSizeBytes adalah batas ukuran default aset (200 KB).
	DefaultMaxSizeBytes int64 = 200 * 1024
)

// ParseSize mengonversi string ukuran seperti "200KB", "1.5MB", atau "1024B" ke byte.
func ParseSize(raw string) (int64, error) {
	s := strings.TrimSpace(strings.ToUpper(raw))
	if s == "" {
		return 0, fmt.Errorf("ukuran tidak boleh kosong")
	}

	units := []struct {
		suffix string
		mult   float64
	}{
		{"GB", 1024 * 1024 * 1024},
		{"MB", 1024 * 1024},
		{"KB", 1024},
		{"B", 1},
	}

	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			numStr := strings.TrimSpace(strings.TrimSuffix(s, u.suffix))
			val, err := strconv.ParseFloat(numStr, 64)
			if err != nil || val < 0 {
				return 0, fmt.Errorf("format ukuran tidak valid %q", raw)
			}
			return int64(val * u.mult), nil
		}
	}

	val, err := strconv.ParseInt(s, 10, 64)
	if err != nil || val < 0 {
		return 0, fmt.Errorf("format ukuran tidak valid %q", raw)
	}
	return val, nil
}

func formatSize(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
	)
	switch {
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.1f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
