package tokens

import (
	"fmt"
	"strconv"
	"strings"
)

func NormalizeSpacing(raw string) (float64, error) {
	s := strings.ToLower(strings.TrimSpace(raw))

	switch {
	case strings.HasSuffix(s, "px"):
		n, err := strconv.ParseFloat(strings.TrimSuffix(s, "px"), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid px value %q: %w", raw, err)
		}
		return n, nil
	case strings.HasSuffix(s, "rem"):
		n, err := strconv.ParseFloat(strings.TrimSuffix(s, "rem"), 64)
		if err != nil {
			return 0, fmt.Errorf("invalid rem value %q: %w", raw, err)
		}
		return n * 16.0, nil
	default:
		return 0, fmt.Errorf("unsupported spacing unit: %q", raw)
	}
}
