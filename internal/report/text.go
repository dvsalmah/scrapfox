package report

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/dvsalmah/scrapfox/internal/model"
	"github.com/muesli/termenv"
)

type textStyles struct {
	title   lipgloss.Style
	section lipgloss.Style
	muted   lipgloss.Style
	ok      lipgloss.Style
	warn    lipgloss.Style
	err     lipgloss.Style
	accent  lipgloss.Style
}

func newTextStyles(w io.Writer, noColor bool) textStyles {
	r := lipgloss.NewRenderer(w)
	if noColor {
		r.SetColorProfile(termenv.Ascii)
	}

	return textStyles{
		title:   r.NewStyle().Bold(true).Foreground(lipgloss.Color("208")),
		section: r.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		muted:   r.NewStyle().Foreground(lipgloss.Color("245")),
		ok:      r.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),
		warn:    r.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		err:     r.NewStyle().Bold(true).Foreground(lipgloss.Color("196")),
		accent:  r.NewStyle().Foreground(lipgloss.Color("81")),
	}
}

// WriteText menulis ScanResult dalam format teks yang mudah dibaca manusia menggunakan lipgloss.
func WriteText(w io.Writer, res *model.ScanResult, noColor bool) error {
	if res == nil {
		return errors.New("hasil scan tidak boleh nil")
	}

	st := newTextStyles(w, noColor)
	var b strings.Builder

	header := "scrapfox"
	if res.ToolVersion != "" {
		header += " " + res.ToolVersion
	}
	b.WriteString(st.title.Render(header))
	if res.Target != "" {
		b.WriteString(" " + st.muted.Render("-> "+res.Target))
	}
	b.WriteString("\n")

	if res.Score != nil {
		writeScoreSection(&b, st, *res.Score, res.Breakdown)
	}
	if res.Tokens != nil {
		writeTokensSection(&b, st, res.Tokens)
	}
	if res.Assets != nil {
		writeAssetsSection(&b, st, res.Assets)
	}
	writeSummarySection(&b, st, res.Summary)
	if len(res.Warnings) > 0 {
		writeWarningsSection(&b, st, res.Warnings)
	}

	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("tulis laporan teks: %w", err)
	}
	return nil
}

func writeScoreSection(b *strings.Builder, st textStyles, score int, bd *model.ScoreBreakdown) {
	b.WriteString("\n")
	b.WriteString(st.section.Render("Health Score"))
	b.WriteString("\n")

	scoreStyle := st.ok
	if score < 50 {
		scoreStyle = st.err
	} else if score < 80 {
		scoreStyle = st.warn
	}
	b.WriteString(fmt.Sprintf("  Skor: %s\n", scoreStyle.Render(fmt.Sprintf("%d/100", score))))

	if bd != nil {
		b.WriteString(st.muted.Render(fmt.Sprintf(
			"  Breakdown: base %d | -%d token | -%d unused | -%d oversized\n",
			bd.Base, bd.TokenPenalty, bd.UnusedPenalty, bd.OversizedPenalty,
		)))
		b.WriteString("\n")
	}
}

func writeTokensSection(b *strings.Builder, st textStyles, tr *model.TokenReport) {
	b.WriteString("\n")
	b.WriteString(st.section.Render(fmt.Sprintf("Design Tokens (threshold ΔE %.2f)", tr.Threshold)))
	b.WriteString("\n")

	if len(tr.Violations) == 0 {
		b.WriteString("  " + st.ok.Render("Tidak ada token violation.") + "\n")
		return
	}

	for _, v := range tr.Violations {
		loc := fmt.Sprintf("%s:%d:%d", v.File, v.Line, v.Column)
		b.WriteString(fmt.Sprintf("  %s [%s] %s", st.accent.Render(loc), v.Kind, st.warn.Render(v.Value)))
		if v.Suggestion != nil {
			s := v.Suggestion
			if s.DeltaE != nil {
				b.WriteString(fmt.Sprintf(" -> %s (%s, ΔE %.2f)", st.ok.Render(s.Token), s.TokenValue, *s.DeltaE))
			} else {
				b.WriteString(fmt.Sprintf(" -> %s (%s)", st.ok.Render(s.Token), s.TokenValue))
			}
			if s.Equivalent != nil {
				b.WriteString(st.muted.Render(fmt.Sprintf(" [padanan %s: %s]", s.Equivalent.Source, s.Equivalent.Name)))
			}
		} else {
			b.WriteString(st.muted.Render(" (tidak ada saran dalam threshold)"))
		}
		b.WriteString("\n")
	}
}

func writeAssetsSection(b *strings.Builder, st textStyles, ar *model.AssetReport) {
	b.WriteString("\n")
	b.WriteString(st.section.Render(fmt.Sprintf("Assets (%s, max %s)", ar.Dir, formatBytes(ar.MaxSize))))
	b.WriteString("\n")

	if len(ar.Unused) == 0 && len(ar.PossiblyUnused) == 0 && len(ar.Oversized) == 0 {
		b.WriteString("  " + st.ok.Render("Tidak ada aset bermasalah.") + "\n")
	} else {
		writeAssetGroup(b, st, "Unused", ar.Unused, st.err)
		writeAssetGroup(b, st, "Possibly Unused", ar.PossiblyUnused, st.warn)
		writeAssetGroup(b, st, "Oversized", ar.Oversized, st.warn)
	}

	if ar.Pruned != nil {
		b.WriteString(fmt.Sprintf(
			"  %s %d file (%s) dipindahkan ke %s\n",
			st.ok.Render("Pruned:"),
			ar.Pruned.Files,
			formatBytes(ar.Pruned.Bytes),
			ar.Pruned.TrashDir,
		))
	}
}

func writeAssetGroup(b *strings.Builder, st textStyles, label string, items []model.Asset, badge lipgloss.Style) {
	if len(items) == 0 {
		return
	}
	b.WriteString(fmt.Sprintf("  %s (%d):\n", badge.Render(label), len(items)))
	for _, a := range items {
		line := fmt.Sprintf("    - %s (%s)", a.Path, formatBytes(a.Bytes))
		if a.Reason != "" {
			line += st.muted.Render(" — " + a.Reason)
		}
		b.WriteString(line + "\n")
	}
}

func writeSummarySection(b *strings.Builder, st textStyles, s model.Summary) {
	b.WriteString("\n")
	b.WriteString(st.section.Render("Ringkasan"))
	b.WriteString("\n")
	b.WriteString(fmt.Sprintf(
		"  Token violations: %d | Unused: %d | Possibly unused: %d | Oversized: %d | Reclaimable: %s\n",
		s.TokenViolations, s.UnusedFiles, s.PossiblyUnused, s.OversizedFiles, formatBytes(s.ReclaimableBytes),
	))
}

func writeWarningsSection(b *strings.Builder, st textStyles, warnings []string) {
	b.WriteString("\n")
	b.WriteString(st.warn.Render("Peringatan"))
	b.WriteString("\n")
	for _, warn := range warnings {
		b.WriteString("  - " + warn + "\n")
	}
}

func formatBytes(n int64) string {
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
