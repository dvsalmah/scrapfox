# AGENTS.md

Panduan untuk agent AI dan kontributor yang mengerjakan **scrapfox**.
Sumber keputusan produk adalah PRD (v0.3 + roadmap v0.4). Jika file ini bertentangan dengan PRD, ikuti PRD dan laporkan konflik tersebut.

---

## 1. Tentang proyek

scrapfox adalah CLI Go single binary yang mengaudit dua hal di project frontend:

1. **Design drift:** nilai warna dan spacing yang ditulis hardcoded padahal token-nya sudah ada di `:root` atau `@theme`.
2. **Asset bloat:** aset statis yang tidak direferensikan, atau ukurannya melebihi batas.

scrapfox adalah **alat audit deterministik, bukan AI agent**. Ia menjalankan perintah, menghasilkan temuan, lalu keluar dengan exit code.

---

## 2. Aturan yang tidak boleh dilanggar

Aturan ini berlaku untuk semua perubahan kode, termasuk yang dibuat agent.

1. **Default read-only.** Tidak ada perintah yang menulis ke disk tanpa flag eksplisit (`--write` atau `--prune`).
2. **Tidak ada penghapusan permanen.** `--prune` hanya memindahkan file ke `.scrapfox/trash/<timestamp>/`. Satu-satunya perintah yang menghapus permanen adalah `trash clean`, dan hanya atas permintaan pengguna.
3. **Guard git.** `--write` dan `--prune` ditolak jika `git status` menunjukkan perubahan yang belum di-commit, atau jika folder bukan repo git. Keduanya boleh dilewati hanya dengan `--force`.
4. **Tanpa jaringan dan tanpa AI.** Tidak boleh ada HTTP call, telemetry, atau pemanggilan LLM di dalam binary.
5. **Deterministik.** Input yang sama harus menghasilkan output yang sama. Jangan gunakan randomness, waktu sistem di luar field yang memang diminta (misalnya timestamp trash), atau urutan map tanpa sorting.
6. **`internal/model` dikunci.** Struct di sana adalah kontrak antara core dan output. Jangan mengubah nama, tipe, tag JSON, atau menambah field tanpa persetujuan kedua pemilik proyek. Lihat bagian 5.
7. **Dependency dibatasi.** Dependency yang disetujui untuk v0.1 adalah github.com/spf13/cobra dan github.com/charmbracelet/lipgloss. bubbles tidak masuk v0.1. Progress bar belum diperlukan karena scan lokal biasanya cepat. Menambah dependency lain memerlukan persetujuan kedua pemilik proyek. Perhitungan ΔE (CIELAB) ditulis sendiri tanpa library.

---

## 3. Batasan scope v0.1

Jangan mengerjakan fitur di luar daftar ini, meskipun terlihat mudah.

**Termasuk v0.1:**
- `tokens`: token dari `:root` dan `@theme` di CSS. Nilai hex dan `rgb()`. Target file `.tsx`, `.jsx`, `.css`. Arbitrary value Tailwind seperti `bg-[#3b82f6]` dan `p-[15px]`. ΔE CIE76 dengan threshold. Spacing dinormalisasi ke px dengan asumsi `1rem = 16px`.
- `tokens --fix` dengan diff. `--write` dengan guard git.
- `assets`: deteksi unused dan possibly unused, oversized (default 200 KB), `--ignore`, `--prune` ke trash, `meta.json` per batch.
- `trash list` dan `trash clean --older-than`.
- `scan`: skor 0–100, `score_breakdown`, `--min-score`.
- `--json` untuk semua perintah.

**Di luar v0.1 (jangan diimplementasikan):**
- `trash restore` (v0.2)
- Parsing `hsl()` (v0.2)
- Parsing `tailwind.config.js` (v0.2)
- Laporan HTML (v0.2)
- Kompresi atau konversi gambar, termasuk WebP (v0.2)
- Optimasi SVG (v0.2, bungkus SVGO)
- Penghapusan CSS selector yang tidak terpakai (wilayah PurgeCSS, tidak masuk roadmap)
- MCP server (kandidat v0.2)

Jika sebuah tugas menyentuh area di luar daftar, hentikan dan tanyakan.

---

## 4. Struktur repo

```
scrapfox/
├── cmd/scrapfox/         # entrypoint dan wiring cobra (pemilik: B)
├── internal/
│   ├── model/            # struct kontrak + golden test (bersama, dikunci)
│   ├── tokens/           # parser CSS, scanner, CIELAB, ΔE, normalisasi (pemilik: A)
│   ├── assets/           # walker, referensi, oversized, prune, trash (pemilik: B)
│   ├── scan/             # gabungan + skor (siapa pun yang selesai duluan)
│   └── report/           # output teks (lipgloss) dan JSON (pemilik: B)
├── npm/                  # wrapper npx (v0.1 hari 12)
├── testdata/
│   ├── golden/           # golden JSON untuk kontrak
│   └── fixture-react/    # proyek React kecil untuk tes integrasi
└── .goreleaser.yaml
```

Module path: `github.com/dvsalmah/scrapfox`. Jangan mengubahnya.

Jangan membuat package baru di luar struktur ini tanpa menyebutkannya di PR.

---

## 5. Kontrak JSON

Kontrak ini paling sensitif, karena GitHub Action dan konsumen CI bergantung padanya.

- **Sumber kebenaran:** `internal/model/model.go`. Dokumentasi PRD bagian 8 mengikuti file ini, bukan sebaliknya.
- **`SchemaVersion` = `"1"`.** Menambah field opsional itu kompatibel. Mengubah nama, tipe, atau makna field harus menaikkan versi.
- **`null` vs `[]`.** Slice yang kosong harus diserialisasi sebagai `[]`, bukan `null`. Inisialisasi dengan `make([]T, 0)`.
- **Field yang tidak dijalankan bernilai `null`**, bukan dihilangkan. Contoh: `score` bernilai `null` saat command `tokens`, dan `tokens` bernilai `null` saat command `assets`.
- **Golden test di `internal/model/golden_test.go`** memakai `DisallowUnknownFields()`. Field yang typo di golden akan langsung gagal.
- **Setiap perubahan output** harus diikuti update golden test dalam commit yang sama.
- **Nilai di golden harus benar secara perhitungan.** Angka ΔE dan nilai token di golden harus sesuai hasil CIE76 yang sebenarnya, bukan dibuat cocok dengan output. Golden contoh di PRD hanya ilustrasi sampai `tokens` sudah jalan.

---

## 6. Aturan perhitungan

### Warna (CIE76)

Pipeline: sRGB → linear RGB → XYZ (D65) → CIELAB → ΔE.

- ΔE = √((L₁−L₂)² + (a₁−a₂)² + (b₁−b₂)²)
- White point D65: Xn = 0.95047, Yn = 1.0, Zn = 1.08883.
- Input hex dan rgb() dinormalisasi ke 0–255 sebelum konversi. Nilai di luar rentang ditolak.
- Nilai referensi untuk test diambil dari internal/tokens/testdata/cielab_ref.csv. File ini adalah satu-satunya sumber kebenaran untuk konversi, dan tidak boleh diganti dengan hasil dari kode yang sedang diuji. Perubahan pada file ini wajib disetujui kedua pemilik proyek.
- Pemeriksaan awal yang wajib lulus: #ffffff → L 100, a 0, b 0, dan #ff0000 → L 53.24, a 80.09, b 67.20, dengan toleransi 0.01.
- Test konversi ditulis sebagai table-driven test di internal/tokens.
suggestion hanya terisi jika ΔE ≤ threshold. Violation tetap dihitung meskipun suggestion-nya null

### Spacing

- Normalisasi ke px: `px` apa adanya, `rem` dikali 16. Unit lain (`%`, `vw`, `vh`, `calc()`, `em`) tidak diperiksa di v0.1.
- `suggestion` hanya terisi jika ada token dengan nilai identik setelah normalisasi.

### Violation dan skor

- Setiap nilai hardcoded dihitung sebagai violation, dengan atau tanpa suggestion.
- Nilai yang identik dengan palet bawaan framework (misalnya `#3b82f6` = Tailwind `blue-500`) tetap violation jika tidak didefinisikan sebagai token proyek. Nama palet hanya dicatat di `equivalent`.
- Formula skor (PRD 6.3): mulai dari 100. −2 per violation (maks 40), −3 per unused (maks 30), −1 per oversized (maks 30). Angka ini belum dikalibrasi. Jangan mengubahnya tanpa keputusan tertulis.

---

## 7. Perilaku CLI

### Flag

- Flag global sudah didaftarkan di `main.go` sebagai persistent flag.
- **Jangan mendaftarkan flag sebelum fiturnya ada.** Misalnya `--write`, `--prune`, `--yes`, dan `--force` ditambahkan di command yang memakainya, saat fitur tersebut dikerjakan. Alasannya, `--help` tidak boleh menjanjikan sesuatu yang belum berfungsi.
- Flag global yang belum diikat ke variabel adalah kondisi sementara. Saat command sudah jalan, flag harus dibaca dari `cmd.Flags()` atau dari variabel yang diikat, bukan dari nilai default.

### Exit code

- `0`: tidak ada temuan, atau skor di atas `--min-score`.
- `1`: ada temuan, atau skor di bawah `--min-score`.
- `2`: error sungguhan (config rusak, path tidak ada, guard git menolak).
- Stub yang belum diimplementasikan boleh mengembalikan exit 0 dengan pesan, tetapi jangan gunakan exit 2 untuk stub.

### Output

- Mode default: teks untuk manusia, dengan `lipgloss` di `internal/report`.
- `--json`: hanya JSON `ScanResult` ke stdout. Jangan mencampur pesan debug ke stdout saat `--json` aktif. Pesan ke stderr.
- `--no-color`: matikan semua styling lipgloss.

### Output fix

- Tanpa `--write`, `--fix` hanya menampilkan diff. Tidak ada byte yang berubah di disk.
- Diff harus bisa dibaca manusia dan stabil urutannya.

---

## 8. Keamanan file dan trash

- Path yang dipindah ke trash harus mempertahankan struktur relatif dari root proyek.
- `meta.json` di `.scrapfox/trash/<timestamp>/` berisi: daftar file asal, ukuran, waktu pemindahan, dan `tool_version`. Format ini dipakai `trash restore` di v0.2, jadi jangan diubah sembarangan.
- Timestamp memakai format `2006-01-02T15-04-05` (aman di Windows dan Unix).
- `--prune` hanya memindahkan file berstatus **unused**. **Possibly unused tidak pernah diprune.**
- Sebelum memindahkan, tampilkan jumlah file dan total ukuran, lalu minta konfirmasi. `--yes` melewati konfirmasi.
- Jangan pernah mengikuti symlink keluar dari root proyek saat memindai atau memindahkan.
- Jangan menulis ke `.git/` atau ke dalam `.scrapfox/trash/` itu sendiri.

---

## 9. Pemindaian file

- Abaikan secara default: `node_modules/`, `.git/`, `dist/`, `.next/`, `build/`, dan `.scrapfox/`.
- `--ignore` menerima glob. Gunakan `doublestar` atau `filepath.WalkDir` dengan pencocokan glob yang eksplisit.
- Path di output selalu relatif terhadap root target dan memakai `/` sebagai pemisah, supaya hasil sama di Windows dan Unix.
- Urutkan hasil (file, lalu baris, lalu kolom) sebelum ditulis, supaya output deterministik.
- Pola dinamis seperti `` `/img/${name}.png` `` memicu status **possibly unused**, bukan unused. Tulis alasan di field `reason`.

---

## 10. Testing

- **Unit test:** setiap package punya `_test.go` sendiri. Gunakan table-driven test untuk konversi warna, normalisasi spacing, dan klasifikasi aset.
- **Golden test:** `internal/model/golden_test.go` membaca `testdata/golden/*.json`. Tambahkan golden baru jika menambah kasus kontrak.
- **Integrasi:** jalankan command terhadap `testdata/fixture-react/` dan bandingkan output `--json` dengan golden yang sesuai.
- **Fixture bersifat stabil.** Jangan ubah `testdata/fixture-react/` tanpa memperbarui golden yang terkait dalam commit yang sama.
- Sebelum commit: `go build ./...`, `go vet ./...`, `gofmt -l .` harus kosong, dan `go test ./...` harus hijau.

---
## 11. Gaya kode

- Ikuti idiom Go standar. Error dikembalikan, bukan di-panic, kecuali pada kesalahan programmer di init.
- Bungkus error dengan konteks: `fmt.Errorf("baca %s: %w", path, err)`.
- Pesan error dan teks bantuan dalam Bahasa Indonesia. Nama identifier, flag, dan JSON key dalam bahasa Inggris, sesuai PRD.
- Komentar di kode boleh Bahasa Indonesia. Komentar exported identifier mengikuti konvensi Go (diawali nama identifier).
- **KISS & YAGNI:** pilih solusi paling sederhana yang jalan. Jangan tambahkan abstraksi, interface, atau generics "untuk jaga-jaga". Tambahkan saat benar-benar dibutuhkan.
- **DRY:** jika logika yang sama muncul di lebih dari 2 tempat (misalnya normalisasi path atau cek glob), ekstrak jadi helper kecil. Jangan over-abstract untuk kode yang baru dipakai sekali.
- **SoC (Separation of Concerns):** pisahkan tugas dengan tegas—parsing, perhitungan (ΔE/skor), operasi filesystem/git, dan formatting output tidak boleh dicampur dalam satu fungsi.
- **Hindari file monster:** satu file fokus pada satu tanggung jawab jelas (misalnya `parser.go`, `color.go`, `scanner.go`, `fix.go` di dalam `internal/tokens/`). Jika satu file mulai tembus ~300–400 baris atau punya terlalu banyak tanggung jawab, pecah jadi file terpisah dalam package yang sama.
- Fungsi pendek dan tujuannya jelas. Hindari global mutable selain yang diperlukan cobra.


---

## 12. Git dan commit

- Commit kecil dan satu tujuan. Format pesan: `<area>: <perubahan>`, misalnya `tokens: parse token dari :root`.
- Area yang valid: `model`, `tokens`, `assets`, `report`, `scan`, `cli`, `test`, `chore`, `docs`.
- Perubahan `internal/model` harus diberi tanda persetujuan: `model: <perubahan> (approved by <nama>)`.
- Jangan force-push ke branch utama.
- Jangan commit file hasil build (`/bin/`, `/dist/`) atau output scrapfox lokal (`.scrapfox/`).

---

## 13. Definition of done per fitur

Sebuah fitur dianggap selesai hanya jika:

- **`tokens`:** keempat golden test lulus (warna dengan padanan, spacing dengan padanan, violation tanpa saran, `assets` saja), konversi CIELAB lulus table test, `--fix` menampilkan diff tanpa menulis, dan `--write` menolak repo yang kotor.
- **`assets`:** deteksi unused dan possibly unused berjalan di fixture, oversized berjalan, `--ignore` bekerja, `--prune` memindahkan ke trash dengan `meta.json`, dan `trash list` serta `trash clean` lulus tes di fixture.
- **`scan`:** skor dan `score_breakdown` sesuai formula, `--min-score` mengembalikan exit code yang benar, dan `--json` cocok dengan golden.

Jika salah satu belum terpenuhi, fitur belum selesai, walaupun kodenya sudah ada.

---

## 14. Saat tidak yakin

Agent yang menemukan sesuatu di luar PRD harus:

1. **Berhenti** sebelum mengubah `internal/model`, menambah dependency, atau mengubah formula skor.
2. **Tuliskan pertanyaannya** dengan jelas: apa yang ditemukan, opsi yang mungkin, dan dampak masing-masing.
3. **Jangan memilih diam-diam.** Pertanyaan baru dicatat sebagai issue GitHub dengan label `open-question`, bukan di PRD.

Keputusan yang sudah tercatat di PRD tidak perlu ditanyakan ulang.