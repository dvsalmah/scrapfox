package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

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
			Run: func(cmd *cobra.Command, args []string) {
				fmt.Println("scrapfox assets: belum diimplementasikan")
			},
		},
		trashCmd,
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(2)
	}
}