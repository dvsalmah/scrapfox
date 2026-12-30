package tokens
import (
	"strings"
	"regexp"

	"github.com/dvsalmah/scrapfox/internal/model"
)

type Match struct{
	File string
	Line int
	Col int
	Value string
	Kind  model.TokenKind
}
var (
	colorRe   = regexp.MustCompile(`#[0-9a-fA-F]{3,8}|rgb\([^)]+\)`)
	spacingRe = regexp.MustCompile(`\d+(?:\.\d+)?(?:px|rem)`)
)

func scanFile(path, content string) []Match {
	matches := make([]Match, 0)
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		_, _ = i, line
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") ||
			strings.HasPrefix(trimmed, "*") || strings.HasPrefix(trimmed, "--") {
			continue
		}
		for _, idx := range colorRe.FindAllStringIndex(line, -1) {
			matches = append(matches, Match{
				File:  path,
				Line:  i + 1,
				Col:   idx[0] + 1,
				Value: line[idx[0]:idx[1]],
				Kind:  model.KindColor,
			})
		}
		for _, idx := range spacingRe.FindAllStringIndex(line, -1) {
			matches = append(matches, Match{
				File:  path,
				Line:  i + 1,
				Col:   idx[0] + 1,
				Value: line[idx[0]:idx[1]],
				Kind:  model.KindSpacing,
			})
		}
	}
	return matches
}