package assets

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/dvsalmah/scrapfox/internal/model"
)

// Options mengatur pemindaian aset statis.
type Options struct {
	Ignore  []string
	MaxSize int64
}

// ScanResult berisi hasil audit aset beserta ringkasan dan peringatan.
type ScanResult struct {
	Report   *model.AssetReport
	Summary  model.Summary
	Warnings []string
}

type assetFile struct {
	relPath string
	bytes   int64
}

type dynamicPattern struct {
	raw    string
	prefix string
	suffix string
}

var (
	assetExts = map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
		".webp": true, ".svg": true, ".ico": true, ".avif": true,
		".bmp": true, ".tiff": true,
		".woff": true, ".woff2": true, ".ttf": true, ".otf": true, ".eot": true,
		".mp4": true, ".webm": true, ".mp3": true, ".wav": true, ".ogg": true,
		".pdf": true,
	}

	codeExts = map[string]bool{
		".tsx": true, ".jsx": true, ".ts": true, ".js": true,
		".mjs": true, ".cjs": true, ".css": true, ".scss": true,
		".html": true, ".vue": true, ".svelte": true, ".mdx": true,
	}

	reDoubleQuote = regexp.MustCompile(`"([^"\r\n]+)"`)
	reSingleQuote = regexp.MustCompile(`'([^'\r\n]+)'`)
	reBacktick    = regexp.MustCompile("`([^`\r\n]+)`")
	reCSSURL      = regexp.MustCompile(`url\(\s*['"]?([^)'"\s]+)['"]?\s*\)`)
)

// Scan memindai root untuk menemukan aset unused, possibly unused, dan oversized.
func Scan(root string, opts Options) (*ScanResult, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("periksa direktori %s: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("path %s bukan direktori", root)
	}

	maxSize := opts.MaxSize
	if maxSize <= 0 {
		maxSize = DefaultMaxSizeBytes
	}

	cfg, err := LoadConfig(root)
	if err != nil {
		return nil, err
	}

	ignorePatterns := make([]string, 0, len(cfg.Ignore)+len(opts.Ignore))
	ignorePatterns = append(ignorePatterns, cfg.Ignore...)
	ignorePatterns = append(ignorePatterns, opts.Ignore...)

	assetsList, codeFiles, err := walkProject(root, ignorePatterns)
	if err != nil {
		return nil, err
	}

	staticRefs, dynPatterns, err := collectReferences(root, codeFiles)
	if err != nil {
		return nil, err
	}

	unused := make([]model.Asset, 0)
	possiblyUnused := make([]model.Asset, 0)
	oversized := make([]model.Asset, 0)
	warnings := make([]string, 0)
	reclaimable := make(map[string]int64)

	for _, a := range assetsList {
		if a.bytes > maxSize {
			oversized = append(oversized, model.Asset{
				Path:   a.relPath,
				Bytes:  a.bytes,
				Reason: fmt.Sprintf("exceeds %s", formatSize(maxSize)),
			})
			reclaimable[a.relPath] = a.bytes
		}

		if hasStaticReference(a.relPath, staticRefs) {
			continue
		}

		if pat, ok := matchDynamicPattern(a.relPath, dynPatterns); ok {
			possiblyUnused = append(possiblyUnused, model.Asset{
				Path:   a.relPath,
				Bytes:  a.bytes,
				Reason: fmt.Sprintf("dynamic pattern: %s", pat.raw),
			})
			continue
		}

		unused = append(unused, model.Asset{
			Path:   a.relPath,
			Bytes:  a.bytes,
			Reason: "no static reference",
		})
		reclaimable[a.relPath] = a.bytes
	}

	sortAssets(unused)
	sortAssets(possiblyUnused)
	sortAssets(oversized)

	var reclaimableBytes int64
	for _, b := range reclaimable {
		reclaimableBytes += b
	}

	report := &model.AssetReport{
		Dir:            ".",
		MaxSize:        maxSize,
		Unused:         unused,
		PossiblyUnused: possiblyUnused,
		Oversized:      oversized,
		Pruned:         nil,
	}

	summary := model.Summary{
		UnusedFiles:      len(unused),
		PossiblyUnused:   len(possiblyUnused),
		OversizedFiles:   len(oversized),
		ReclaimableBytes: reclaimableBytes,
	}

	return &ScanResult{
		Report:   report,
		Summary:  summary,
		Warnings: warnings,
	}, nil
}

func walkProject(root string, ignorePatterns []string) ([]assetFile, []string, error) {
	var assetsList []assetFile
	var codeFiles []string

	err := filepath.WalkDir(root, func(fullPath string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		// Jangan pernah mengikuti symlink keluar atau masuk saat memindai.
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		rel, err := filepath.Rel(root, fullPath)
		if err != nil {
			return fmt.Errorf("hitung path relatif %s: %w", fullPath, err)
		}
		if rel == "." {
			return nil
		}

		relSlash := filepath.ToSlash(rel)

		if d.IsDir() {
			if defaultIgnoredDirs[d.Name()] || IsIgnored(relSlash, ignorePatterns) {
				return filepath.SkipDir
			}
			return nil
		}

		if IsIgnored(relSlash, ignorePatterns) {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if assetExts[ext] {
			info, err := d.Info()
			if err != nil {
				return fmt.Errorf("baca info %s: %w", fullPath, err)
			}
			assetsList = append(assetsList, assetFile{
				relPath: relSlash,
				bytes:   info.Size(),
			})
			return nil
		}

		if codeExts[ext] {
			codeFiles = append(codeFiles, relSlash)
		}
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("pindai direktori %s: %w", root, err)
	}

	sort.Slice(assetsList, func(i, j int) bool {
		return assetsList[i].relPath < assetsList[j].relPath
	})
	sort.Strings(codeFiles)
	return assetsList, codeFiles, nil
}

func collectReferences(root string, codeFiles []string) ([]string, []dynamicPattern, error) {
	refSet := make(map[string]struct{})
	dynMap := make(map[string]dynamicPattern)

	for _, rel := range codeFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, nil, fmt.Errorf("baca %s: %w", rel, err)
		}
		content := string(data)

		for _, re := range []*regexp.Regexp{reDoubleQuote, reSingleQuote, reCSSURL} {
			for _, m := range re.FindAllStringSubmatch(content, -1) {
				if norm := normalizeRef(m[1]); norm != "" {
					refSet[norm] = struct{}{}
				}
			}
		}

		for _, m := range reBacktick.FindAllStringSubmatch(content, -1) {
			raw := m[1]
			if strings.Contains(raw, "${") {
				if pat, ok := parseDynamicPattern(raw); ok {
					dynMap[pat.raw] = pat
				}
				continue
			}
			if norm := normalizeRef(raw); norm != "" {
				refSet[norm] = struct{}{}
			}
		}
	}

	refs := make([]string, 0, len(refSet))
	for r := range refSet {
		refs = append(refs, r)
	}
	sort.Strings(refs)

	dyn := make([]dynamicPattern, 0, len(dynMap))
	for _, p := range dynMap {
		dyn = append(dyn, p)
	}
	sort.Slice(dyn, func(i, j int) bool {
		return dyn[i].raw < dyn[j].raw
	})

	return refs, dyn, nil
}

func normalizeRef(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "data:") {
		return ""
	}
	if idx := strings.IndexAny(s, "?#"); idx >= 0 {
		s = s[:idx]
	}
	s = filepath.ToSlash(s)
	for strings.HasPrefix(s, "../") || strings.HasPrefix(s, "./") {
		if strings.HasPrefix(s, "../") {
			s = strings.TrimPrefix(s, "../")
		} else {
			s = strings.TrimPrefix(s, "./")
		}
	}
	s = strings.TrimPrefix(s, "@/")
	s = strings.TrimPrefix(s, "~/")
	s = strings.TrimPrefix(s, "/")
	return s
}

func parseDynamicPattern(raw string) (dynamicPattern, bool) {
	first := strings.Index(raw, "${")
	last := strings.LastIndex(raw, "}")
	if first < 0 || last < first {
		return dynamicPattern{}, false
	}

	prefix := normalizeRef(raw[:first])
	suffix := raw[last+1:]
	if idx := strings.IndexAny(suffix, "?#"); idx >= 0 {
		suffix = suffix[:idx]
	}

	ext := strings.ToLower(filepath.Ext(suffix))
	if prefix == "" && !assetExts[ext] {
		return dynamicPattern{}, false
	}

	return dynamicPattern{
		raw:    raw,
		prefix: prefix,
		suffix: suffix,
	}, true
}

func hasStaticReference(assetPath string, refs []string) bool {
	candidates := assetCandidates(assetPath)
	for _, ref := range refs {
		for _, cand := range candidates {
			if ref == cand || strings.HasSuffix(cand, "/"+ref) {
				return true
			}
		}
	}
	return false
}

func matchDynamicPattern(assetPath string, patterns []dynamicPattern) (dynamicPattern, bool) {
	candidates := assetCandidates(assetPath)
	for _, pat := range patterns {
		for _, cand := range candidates {
			if (pat.prefix == "" || strings.HasPrefix(cand, pat.prefix)) &&
				(pat.suffix == "" || strings.HasSuffix(cand, pat.suffix)) {
				return pat, true
			}
		}
	}
	return dynamicPattern{}, false
}

func assetCandidates(assetPath string) []string {
	cands := []string{assetPath}
	if strings.HasPrefix(assetPath, "public/") {
		cands = append(cands, strings.TrimPrefix(assetPath, "public/"))
	}
	return cands
}

func sortAssets(items []model.Asset) {
	sort.Slice(items, func(i, j int) bool {
		return items[i].Path < items[j].Path
	})
}
