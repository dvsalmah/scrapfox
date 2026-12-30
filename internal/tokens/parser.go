package tokens
import (
	"regexp"
	"strings"

	"github.com/dvsalmah/scrapfox/internal/model"
)
type Token struct {
	Name string
	Value string
	Kind model.TokenKind
}
func stripComments(css string) string {
	re := regexp.MustCompile(`(?s)/\*.*?\*/`)
	return re.ReplaceAllString(css, "")
}
func extractBlocks(css string) []string {
	re := regexp.MustCompile(`(?s)(?::root|@theme)\s*\{(.*?)\}`)
	matches := re.FindAllStringSubmatch(css, -1)

	blocks := make([]string, 0, len(matches))
	for _, m := range matches {
		blocks = append(blocks, m[1])
	}
	return blocks
}
func parseDec(block string) []Token {
	re := regexp.MustCompile(`([^:\s][^;\s]*)\s*:\s*([^;]+);?`)
	matches := re.FindAllStringSubmatch(block, -1)

	tokens := make([]Token, 0, len(matches))
	for _, m := range matches {
		name := strings.TrimSpace(m[1])
		value := strings.TrimSpace(m[2])

		if !strings.HasPrefix(name, "--") {
			continue
		}

		kind, ok := classifyValue(value)
		if !ok {
			continue
		}

		tokens = append(tokens, Token{
			Name:  name,
			Value: value,
			Kind:  kind,
		})
	}
	return tokens
}
func classifyValue(value string) (model.TokenKind, bool) {
	value = strings.ToLower(value)

	if strings.HasPrefix(value, "#") || strings.HasPrefix(value, "rgb(") {
		return model.KindColor, true
	}

	if strings.HasSuffix(value, "px") || strings.HasSuffix(value, "rem") {
		return model.KindSpacing, true
	}

	return "", false
}
func ParseCSS(content string) []Token{
	css := stripComments(content)
	blocks := extractBlocks(css)

	tokens := make([]Token, 0)
	for _, block := range blocks {
		tokens = append(tokens, parseDec(block)...)
	}
	return tokens
}