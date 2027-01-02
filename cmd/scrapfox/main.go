package main

import (
	"fmt"
	"os"

	"github.com/dvsalmah/scrapfox/internal/assets"
	"github.com/dvsalmah/scrapfox/internal/model"
	"github.com/dvsalmah/scrapfox/internal/report"
	"github.com/spf13/cobra"
)

const toolVersion = "0.1.0-dev"

func main() {
	rootCmd := &cobra.Command{
		Use:   "scrapfox",
		Short: "Sapu design drift dan asset bloat dari project frontend, dalam satu binary.",
	}

	// Flag global (PRD 6.4). Belum diikat ke variabel, jadi aman untuk stub.
	pf := rootCmd.PersistentFlags()
	pf.Bool("json", false, "output JSON untuk CI")
	pf.StringArray("ignore", nil, "glob path yang dikecualikan (bisa diulang)")
	pf.Float64("threshold", 2.3, "ambang ΔE untuk rekomendasi warna")
	pf.String("max-size", "200KB", "batas ukuran file untuk dianggap oversized")
	pf.Int("min-score", -1, "gagal (exit 1) jika skor di bawah nilai ini; -1 berarti nonaktif")
	pf.Bool("no-color", false, "matikan warna output")

	trashCmd := &cobra.Command{
		Use:   "trash",
		Short: "Kelola aset yang dipindahkan ke .scrapfox/trash/",
	}
	trashCmd.AddCommand(
		&cobra.Command{
			Use:   "list",
			Short: "Tampilkan batch di .scrapfox/trash/",
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("scrapfox trash list: belum diimplementasikan")
			},
		},
		&cobra.Command{
			Use:   "clean",
			Short: "Hapus permanen batch trash yang lebih tua dari durasi",
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("scrapfox trash clean: belum diimplementasikan")
			},
		},
	)

	rootCmd.AddCommand(
		&cobra.Command{
			Use:   "scan [path]",
			Short: "Audit design token dan aset sekaligus dengan health score",
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("scrapfox scan: belum diimplementasikan")
			},
		},
		&cobra.Command{
			Use:   "tokens [path]",
			Short: "Deteksi nilai warna dan spacing hardcoded",
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("scrapfox tokens: belum diimplementasikan")
			},
		},
		&cobra.Command{
			Use:   "assets [path]",
			Short: "Deteksi aset unused dan oversized",
			Args:  cobra.MaximumNArgs(1),
			Run: func(cmd *cobra.Command, args []string) {
				os.Exit(runAssets(cmd, args))
			},
		},
		trashCmd,
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(2)
	}
}

func runAssets(cmd *cobra.Command, args []string) int {
	target := "."
	if len(args) > 0 {
		target = args[0]
	}

	jsonOut, _ := cmd.Flags().GetBool("json")
	noColor, _ := cmd.Flags().GetBool("no-color")
	ignorePatterns, _ := cmd.Flags().GetStringArray("ignore")
	maxSizeRaw, _ := cmd.Flags().GetString("max-size")

	maxSize, err := assets.ParseSize(maxSizeRaw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: --max-size tidak valid: %v\n", err)
		return 2
	}

	scanRes, err := assets.Scan(target, assets.Options{
		Ignore:  ignorePatterns,
		MaxSize: maxSize,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	res := &model.ScanResult{
		SchemaVersion: model.SchemaVersion,
		ToolVersion:   toolVersion,
		Target:        target,
		Score:         nil,
		Breakdown:     nil,
		Tokens:        nil,
		Assets:        scanRes.Report,
		Summary:       scanRes.Summary,
		Warnings:      scanRes.Warnings,
	}

	if jsonOut {
		if err := report.WriteJSON(os.Stdout, res); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 2
		}
	} else {
		if err := report.WriteText(os.Stdout, res, noColor); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			return 2
		}
	}

	if scanRes.Summary.UnusedFiles > 0 || scanRes.Summary.PossiblyUnused > 0 || scanRes.Summary.OversizedFiles > 0 {
		return 1
	}
	return 0
}
