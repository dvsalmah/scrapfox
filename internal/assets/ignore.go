package assets

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Config merepresentasikan konfigurasi opsional di scrapfox.config.json.
type Config struct {
	Ignore []string `json:"ignore"`
}

var defaultIgnoredDirs = map[string]bool{
	"node_modules": true,
	".git":         true,
	"dist":         true,
	".next":        true,
	"build":        true,
	".scrapfox":    true,
}

// LoadConfig membaca scrapfox.config.json di root jika ada.
// Jika file tidak ada, mengembalikan Config kosong tanpa error.
func LoadConfig(root string) (Config, error) {
	cfgPath := filepath.Join(root, "scrapfox.config.json")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("baca %s: %w", cfgPath, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", cfgPath, err)
	}
	return cfg, nil
}

// IsIgnored mengecek apakah relPath (dengan pemisah '/') cocok dengan salah satu pola glob.
func IsIgnored(relPath string, patterns []string) bool {
	normPath := strings.TrimPrefix(path.Clean(filepath.ToSlash(relPath)), "./")
	for _, pat := range patterns {
		normPat := strings.TrimPrefix(path.Clean(filepath.ToSlash(pat)), "./")
		if normPat == "" || normPat == "." {
			continue
		}
		if MatchGlob(normPat, normPath) {
			return true
		}
	}
	return false
}

// MatchGlob mencocokkan pola glob (mendukung *, ?, dan **) terhadap path berpemisah '/'.
func MatchGlob(pattern, target string) bool {
	patSegs := splitSegments(pattern)
	tgtSegs := splitSegments(target)
	return matchSegments(patSegs, tgtSegs)
}

func splitSegments(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func matchSegments(pat, tgt []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			// Lewati ** berurutan.
			for len(pat) > 1 && pat[1] == "**" {
				pat = pat[1:]
			}
			if len(pat) == 1 {
				return true
			}
			for i := 0; i <= len(tgt); i++ {
				if matchSegments(pat[1:], tgt[i:]) {
					return true
				}
			}
			return false
		}

		if len(tgt) == 0 {
			return false
		}
		matched, err := path.Match(pat[0], tgt[0])
		if err != nil || !matched {
			return false
		}
		pat = pat[1:]
		tgt = tgt[1:]
	}
	return len(tgt) == 0
}
