# PRD: scrapfox

**Versi:** 0.3 
**Lisensi:** MIT  
**Tagline:** *Sapu design drift dan asset bloat dari project frontend, dalam satu binary.*

**Changelog 0.2 → 0.3:** Kontrak JSON dikoreksi (threshold dan normalisasi spacing), struct disamakan dengan `internal/model`, aturan palet bawaan dan perhitungan violation dimasukkan ke fitur, guard git berlaku untuk `--prune`, dan pertanyaan yang sudah diputuskan dihapus dari daftar terbuka.

---

## 1. Ringkasan

scrapfox adalah CLI berbasis Go yang mengaudit dua masalah kebersihan frontend: nilai desain yang ditulis hardcoded (bukan memakai design token), dan aset statis yang tidak terpakai atau terlalu besar. Tool ini berjalan tanpa konfigurasi, tanpa `node_modules`, dan secara default hanya membaca. Perubahan ke disk hanya terjadi jika pengguna memintanya secara eksplisit.

scrapfox adalah alat audit deterministik, bukan AI agent. Ia menjalankan perintah, menghasilkan temuan, lalu selesai dengan exit code. Tidak ada LLM, tidak ada keputusan yang diambil sendiri, dan tidak ada panggilan jaringan.

Nama "scrapfox" tidak berhubungan dengan web scraping. README dan tagline harus langsung menjelaskan bahwa ini adalah audit token dan aset.

## 2. Latar Belakang dan Masalah

### Design drift

Developer sering menulis nilai hardcoded seperti `#3b82f6` atau `p-[15px]` di komponen, padahal token untuk nilai tersebut sudah ada di `:root` atau `@theme`. Masalah ini paling terasa di proyek yang tidak memaksakan penggunaan token.

Di proyek Tailwind, jalur standarnya sudah tersedia: definisikan token di `@theme`, lalu pakai utility seperti `bg-primary` atau `p-4`. Namun Tailwind tidak melarang arbitrary value, sehingga `bg-[#3b82f6]` tetap valid dan tidak memberi peringatan. Nilai seperti ini sering masuk dari desain di Figma, atau karena token yang dibutuhkan belum dibuat. Ada juga kasus di mana nilai tersebut sama dengan palet bawaan Tailwind (misalnya `blue-500` di v3 bernilai `#3b82f6`), sehingga ditulis ulang secara manual tanpa disadari.

Akibatnya, perubahan brand color harus dicari manual di banyak file, dan konsistensi visual pelan-pelan rusak. Ketika tim tidak menemukan semua tempat yang perlu diubah, sebagian UI tertinggal dengan warna lama.

### Asset bloat

Gambar dan SVG yang sudah tidak direferensikan tetap tinggal di `/public` atau `/assets`. File yang terlalu besar memperlambat halaman, tetapi jarang ada yang memeriksanya secara berkala.

Saat ini belum ada alat yang menangani dua masalah ini sekaligus, dengan cara yang ringan, mudah dijalankan di CI, dan tidak bergantung pada framework tertentu.

## 3. Analisis Kompetitor

Lima tool di bawah ini adalah referensi terdekat. Masing-masing sudah matang di wilayahnya, tetapi tidak ada yang menutup kedua masalah di atas.

| Tool | Yang dilakukan | Ekosistem | Yang tidak dilakukan |
| --- | --- | --- | --- |
| **knip** (13k stars) | Mencari unused files, dependencies, dan exports di proyek JS/TS | Node.js, npm | Tidak memeriksa design token atau aset statis |
| **stylelint** (150+ rules) | Linter CSS dengan plugin dan auto-fix | Node.js, npm | Tidak tahu token mana yang seharusnya dipakai, dan tidak memeriksa aset |
| **eslint-plugin-tailwindcss** | Lint class Tailwind, termasuk rule untuk melarang arbitrary value | Node.js, npm, ESLint | Hanya melarang tanpa memberi rekomendasi token terdekat, tidak bekerja di CSS biasa, dan tidak memeriksa aset |
| **PurgeCSS** | Menghapus selector CSS yang tidak cocok dengan konten | Node.js, biasanya di build pipeline | Tidak mengaudit nilai hardcoded, tidak memeriksa file gambar |
| **SVGO** | Mengoptimasi file SVG | Node.js | Hanya SVG, tidak tahu tentang penggunaan atau token |

### Posisi scrapfox

Ada tiga hal yang tidak dilakukan tool di atas:

1. **Rekomendasi token terdekat secara perseptual.** Lint hanya melarang nilai, sedangkan scrapfox menjelaskan token mana yang paling dekat beserta ΔE-nya, misalnya "`#3b82f6` paling dekat dengan `--color-primary` (ΔE 1.9)". Ini nilai utama tool.
2. **Bekerja di CSS biasa, bukan hanya Tailwind.** Proyek dengan CSS variables murni punya masalah yang sama, dan tidak ada tool lint yang fokus ke sana.
3. **Menyebut padanan utility bawaan bila ada.** `p-[16px]` setara dengan `p-4`, sehingga tool bisa menyebutkannya sebagai keterangan.

### Pelajaran dari kompetitor

- **knip** menunjukkan bahwa deteksi "unused" harus jujur tentang false positive dan menyediakan cara untuk mengecualikannya. Pola ini kita adopsi.
- **stylelint** menunjukkan pentingnya pesan error yang jelas dan exit code yang konsisten untuk CI.
- **eslint-plugin-tailwindcss** membuktikan bahwa aturan arbitrary value diminati. Kita melanjutkan dari titik itu dengan rekomendasi yang lebih kaya.
- **PurgeCSS** paling mirip dengan kebutuhan "unused", tetapi fokusnya selector, bukan file. Kita sengaja tidak masuk ke wilayah itu di v0.1.

README harus mendukung klaim ini dengan tabel perbandingan yang jujur seperti di atas.

## 4. Tujuan dan Non-Goals

### Tujuan v0.1

- Mendeteksi nilai hardcoded, dengan rekomendasi token terdekat dan skor kemiripan warna yang bisa dipercaya.
- Mendeteksi aset unused dan oversized dengan tingkat false positive yang bisa dikelola.
- Menghasilkan output yang bisa dibaca manusia dan dikonsumsi mesin (`--json`).
- Berjalan sebagai satu binary, didistribusikan juga lewat `npx`.

### Non-goals v0.1

- Tidak mengoptimasi atau mengompres gambar (WebP ditunda ke v0.2).
- Tidak mem-parse `tailwind.config.js` (Tailwind v3). Hanya token CSS dari `:root` dan `@theme` (Tailwind v4).
- Tidak menghapus CSS selector yang tidak terpakai (itu wilayah PurgeCSS).
- Tidak mengoptimasi SVG (itu wilayah SVGO). Bisa dibungkus di v0.2.
- Tidak ada laporan HTML (masuk v0.2).
- Tidak ada AI, tidak ada panggilan jaringan, dan tidak ada penghapusan permanen.

## 5. Target Pengguna

- **Developer frontend di tim kecil hingga menengah** yang ingin menjaga konsistensi desain tanpa review manual yang melelahkan.
- **Maintainer repo** yang ingin membersihkan `/public` secara berkala.
- **Tim yang punya CI** dan ingin gate sederhana untuk skor atau jumlah violation.

## 6. Fitur dan Requirement

### 6.1 `tokens`: Design token linter

#### Input

- Token dibaca dari `:root { --name: value; }` dan `@theme { --name: value; }` di file CSS.
- Format nilai yang didukung v0.1: hex dan `rgb()`. `hsl()` masuk v0.2.
- File yang dipindai: `.tsx`, `.jsx`, `.css`.

#### Deteksi

- **Warna hardcoded:** literal hex atau `rgb()` di luar definisi token, dan arbitrary value Tailwind seperti `bg-[#3b82f6]`.
- **Spacing hardcoded:** nilai panjang di luar definisi token yang setelah dinormalisasi sama dengan token spacing, dan arbitrary value seperti `p-[15px]`.

#### Normalisasi spacing

Semua nilai panjang dinormalisasi ke px dengan asumsi `1rem = 16px`. Jadi `16px` dan `1rem` dianggap identik. Nilai yang tidak bisa dikonversi (misalnya `%`, `vw`, `calc()`) tidak diperiksa di v0.1.

#### Aturan palet bawaan

Nilai yang identik dengan palet framework (misalnya Tailwind `blue-500` = `#3b82f6`) tetap dihitung sebagai violation jika tidak didefinisikan sebagai token proyek. Saran utama selalu token proyek. Nama palet bawaan hanya ditampilkan sebagai `equivalent`.

#### Perhitungan violation

Setiap nilai hardcoded dihitung sebagai violation, dengan atau tanpa saran. Dengan begitu skor dan jumlah `token_violations` tidak berubah hanya karena `--threshold` diubah.

#### Rekomendasi

- Untuk warna, hitung ΔE (CIE76) antara nilai hardcoded dan setiap token warna. Konversi dilakukan RGB → XYZ → CIELAB, dan perhitungannya ditulis sendiri tanpa dependency.
- Field `suggestion` hanya terisi jika ΔE ≤ threshold. Default-nya **2.3**, yaitu ambang *just noticeable difference* yang umum dipakai. Bisa diubah lewat `--threshold`.
- Untuk spacing, `suggestion` hanya terisi jika ada token dengan nilai identik setelah normalisasi.

#### Fix (`--fix`)

- Tanpa `--write`, `--fix` hanya menampilkan diff.
- Dengan `--write`, perubahan ditulis ke disk. Lihat bagian 7 untuk guard git.

### 6.2 `assets`: Asset detector

#### Deteksi unused

- Pindai referensi di kode: string literal, `url()` di CSS, dan `src`/`href` di JSX/TSX.
- Hasil diklasifikasikan sebagai **"unused"** atau **"possibly unused"**. Kategori kedua dipakai jika file terdeteksi di kode dalam bentuk template string atau path dinamis, sehingga kepastian tidak bisa diberikan.
- Pola dinamis seperti `` `/img/${name}.png` `` memicu status "possibly unused", bukan "unused".

#### Deteksi oversized

- Batas default: **200 KB** per file. Bisa diubah lewat `--max-size`.
- Aset bisa muncul di daftar oversized dan unused sekaligus. Ini disengaja, dan `reclaimable_bytes` tetap dihitung sekali.

#### Pengecualian

- Flag `--ignore` menerima glob pattern.
- Config opsional `scrapfox.config.json` untuk allowlist yang menetap.

#### Prune (`--prune`)

- Default hanya menampilkan daftar.
- Dengan `--prune`, file **dipindahkan** ke `.scrapfox/trash/<timestamp>/`, tidak dihapus permanen untuk keperluan restore di v0.2.
- Sebelum memindahkan, tool menampilkan jumlah file dan total ukuran, lalu meminta konfirmasi. Flag `--yes` melewati konfirmasi.
- Hanya file berstatus "unused" yang bisa diprune. "Possibly unused" tidak pernah diprune otomatis.
- `--prune` tunduk pada guard git yang sama dengan `--write` (lihat bagian 7).
- Setiap batch prune menulis `meta.json` di `.scrapfox/trash/<timestamp>/` berisi daftar file asal, ukuran, waktu pemindahan, dan versi tool. Metadata ini dipakai untuk `trash restore` di v0.2.

### 6.3 `scan`: Health score

Menjalankan `tokens` dan `assets` sekaligus, lalu menampilkan skor 0–100.

#### Formula awal (draft, belum dikalibrasi)

- Mulai dari 100.
- Kurangi 2 poin per token violation, maksimal 40 poin. Semua violation dihitung, termasuk yang tanpa saran.
- Kurangi 3 poin per aset unused, maksimal 30 poin.
- Kurangi 1 poin per aset oversized, maksimal 30 poin.

Angka-angka ini adalah tebakan awal. Sebelum skor dipublikasikan, formula dikalibrasi dengan menjalankan tool di 5–10 repo nyata dengan kondisi berbeda: bersih, campuran, berantakan, dan minimal satu proyek Tailwind dengan palet default. Bobot disesuaikan sampai urutan skor sesuai kondisi repo. Setiap angka harus punya alasan yang tertulis di dokumentasi.

Skor dan komponen penyusunnya (`score_breakdown`) ditampilkan di output agar transparan dan bisa diperdebatkan. Untuk v0.1, skor tidak dijadikan headline di README atau demo sampai kalibrasi selesai. Fokus utama tetap pada temuan spesifik.

### 6.4 Flag global

| Flag | Fungsi |
| --- | --- |
| `--json` | Output mesin untuk CI |
| `--ignore <glob>` | Mengecualikan path |
| `--threshold <n>` | ΔE threshold (default 2.3) |
| `--max-size <size>` | Batas oversized (default 200KB) |
| `--min-score <n>` | Gagal jika skor di bawah n (untuk CI) |
| `--write` | Menulis perubahan `--fix` ke disk |
| `--prune` | Memindahkan file unused ke trash (khusus `assets`) |
| `--yes` | Melewati konfirmasi `--prune` |
| `--force` | Melewati guard git untuk `--write` dan `--prune` |
| `--no-color` | Matikan warna lipgloss |
| `scrapfox trash list` | Menampilkan batch di `.scrapfox/trash/` beserta jumlah file, ukuran, dan tanggal |
| `scrapfox trash clean --older-than <durasi>` | Menghapus permanen batch yang lebih tua dari durasi. Meminta konfirmasi kecuali `--yes` |
| `scrapfox trash restore <timestamp>` | Mengembalikan satu batch ke lokasi asal. Menolak menimpa file yang sudah ada kecuali `--force`. Tunduk pada guard git |

#### Exit code

- `0`: tidak ada temuan, atau skor di atas `--min-score`.
- `1`: ada temuan, atau skor di bawah `--min-score`.
- `2`: error (config rusak, path tidak ada, guard git menolak, dan sejenisnya).

## 7. Prinsip Keamanan dan Kepercayaan

Karena tool ini bisa menulis dan memindahkan file, kepercayaan pengguna adalah hal yang paling menentukan.

1. **Default read-only.** Tidak ada perintah yang menulis tanpa flag eksplisit.
2. **Tidak ada penghapusan permanen.** Prune selalu memindahkan ke `.scrapfox/trash/`.
3. **Guard git untuk setiap perubahan ke disk.** `--write` dan `--prune` ditolak jika `git status` menunjukkan perubahan yang belum di-commit, dan `--force` diperlukan untuk melewatinya. Jika folder bukan repo git, keduanya juga ditolak kecuali dengan `--force`.
4. **Output diff sebelum tulis.** Pengguna selalu bisa melihat perubahan sebelum menerapkannya.
5. **Deterministik.** Input yang sama selalu menghasilkan output yang sama, tanpa randomness dan tanpa jaringan.

## 8. Arsitektur dan Kontrak Data

Pembagian kerja A dan B bergantung pada satu hal: struct di `internal/model`. Struct ini disepakati sebelum coding dimulai dan tidak boleh diubah sepihak. Perubahan wajib disetujui kedua pihak.

### Kontrak Go (`internal/model`)

```go
package model

// SchemaVersion dinaikkan jika ada perubahan yang memutus kompatibilitas JSON.
const SchemaVersion = "1"

// ScanResult adalah kontrak utama antara core dan output.
// Field yang tidak dijalankan bernilai null, bukan dihilangkan,
// supaya bentuk JSON selalu sama untuk konsumen CI.
type ScanResult struct {
    SchemaVersion string          `json:"schema_version"`
    ToolVersion   string          `json:"tool_version"`
    Target        string          `json:"target"`
    Score         *int            `json:"score"`            // null jika command bukan `scan`
    Breakdown     *ScoreBreakdown `json:"score_breakdown"`  // null jika command bukan `scan`
    Tokens        *TokenReport    `json:"tokens"`           // null jika hanya `assets`
    Assets        *AssetReport    `json:"assets"`           // null jika hanya `tokens`
    Summary       Summary         `json:"summary"`
    Warnings      []string        `json:"warnings"`         // config tidak valid, pola dinamis, dll.
}

type Summary struct {
    TokenViolations  int   `json:"token_violations"`
    UnusedFiles      int   `json:"unused_files"`
    PossiblyUnused   int   `json:"possibly_unused_files"`
    OversizedFiles   int   `json:"oversized_files"`
    ReclaimableBytes int64 `json:"reclaimable_bytes"` // unused + oversized, tanpa dobel hitung
}

// ScoreBreakdown menampilkan asal setiap poin pengurangan agar skor bisa diaudit.
type ScoreBreakdown struct {
    Base             int `json:"base"`              // selalu 100
    TokenPenalty     int `json:"token_penalty"`     // maks 40
    UnusedPenalty    int `json:"unused_penalty"`    // maks 30
    OversizedPenalty int `json:"oversized_penalty"` // maks 30
}

// ---------- tokens ----------

type TokenKind string

const (
    KindColor   TokenKind = "color"
    KindSpacing TokenKind = "spacing"
)

type TokenReport struct {
    Threshold  float64          `json:"threshold"` // ΔE, hanya berlaku untuk kind color
    Violations []TokenViolation `json:"violations"`
}

// TokenViolation dihitung untuk setiap nilai hardcoded, dengan atau tanpa saran.
// Suggestion hanya terisi jika ΔE <= threshold (warna) atau ada nilai identik (spacing).
type TokenViolation struct {
    File       string      `json:"file"`
    Line       int         `json:"line"`
    Column     int         `json:"column"`
    Kind       TokenKind   `json:"kind"`
    Value      string      `json:"value"`      // contoh: "#3b82f6" atau "15px"
    Suggestion *Suggestion `json:"suggestion"` // null jika tidak ada saran
}

type Suggestion struct {
    Token      string      `json:"token"`       // contoh: "--color-primary"
    TokenValue string      `json:"token_value"` // contoh: "#2563eb"
    DeltaE     *float64    `json:"delta_e"`     // null untuk kind spacing
    Equivalent *Equivalent `json:"equivalent"`  // null jika tidak ada padanan bawaan
}

// Equivalent adalah padanan dari palet atau utility bawaan framework.
// Ini hanya keterangan tambahan. Saran utama tetap Token.
type Equivalent struct {
    Source string `json:"source"` // contoh: "tailwind-v3", "tailwind-v4"
    Name   string `json:"name"`   // contoh: "blue-500" atau "p-4"
    Value  string `json:"value"`  // contoh: "#3b82f6" atau "1rem"
}

// ---------- assets ----------

type AssetReport struct {
    Dir           string       `json:"dir"`
    MaxSize       int64        `json:"max_size"`
    Unused        []Asset      `json:"unused"`
    PossiblyUnused []Asset     `json:"possibly_unused"`
    Oversized     []Asset      `json:"oversized"`
    Pruned        *PruneResult `json:"pruned"` // null jika --prune tidak dipakai
}

// Asset bisa muncul di Oversized sekaligus di Unused. Itu disengaja.
type Asset struct {
    Path   string `json:"path"`
    Bytes  int64  `json:"bytes"`
    Reason string `json:"reason"` // contoh: "no static reference", "dynamic pattern: /img/${name}.png"
}

type PruneResult struct {
    TrashDir string `json:"trash_dir"` // contoh: ".scrapfox/trash/2026-12-27T10-00-00"
    Files    int    `json:"files"`
    Bytes    int64  `json:"bytes"`
}
```

### Contoh output warna dengan padanan

ΔE 1.9 berada di bawah threshold 2.3, sehingga saran ditampilkan.

```json
{
  "file": "src/Button.tsx",
  "line": 12,
  "column": 18,
  "kind": "color",
  "value": "#3b82f6",
  "suggestion": {
    "token": "--color-primary",
    "token_value": "#2563eb",
    "delta_e": 1.9,
    "equivalent": {
      "source": "tailwind-v3",
      "name": "blue-500",
      "value": "#3b82f6"
    }
  }
}
```

### Contoh output spacing dengan padanan

`16px` dan `1rem` identik setelah normalisasi.

```json
{
  "file": "src/Card.tsx",
  "line": 8,
  "column": 14,
  "kind": "spacing",
  "value": "16px",
  "suggestion": {
    "token": "--spacing-4",
    "token_value": "1rem",
    "delta_e": null,
    "equivalent": {
      "source": "tailwind-v4",
      "name": "p-4",
      "value": "1rem"
    }
  }
}
```

### Contoh violation tanpa saran

ΔE terdekat berada di atas threshold, sehingga `suggestion` bernilai `null`, tetapi violation tetap dihitung dalam skor.

```json
{
  "file": "src/Banner.tsx",
  "line": 3,
  "column": 9,
  "kind": "color",
  "value": "#ff5a1f",
  "suggestion": null
}
```

### Catatan kontrak

- Slice harus diinisialisasi (misalnya `make([]TokenViolation, 0)`) supaya JSON menghasilkan `[]`, bukan `null`.
- `SchemaVersion` tetap `"1"` sampai ada rilis publik. Penambahan field opsional dianggap kompatibel. Perubahan nama atau tipe field harus menaikkan versi.
- Kontrak dikunci dengan golden test JSON di `testdata/`. Empat kasus minimum: warna dengan padanan, spacing dengan padanan, violation tanpa saran, dan hasil `assets` saja.

### Struktur direktori

```text
scrapfox/
├── cmd/scrapfox/          # entrypoint, cobra
├── internal/
│   ├── model/             # struct kontrak (bersama)
│   ├── tokens/            # parser CSS, scanner, CIELAB, ΔE, normalisasi
│   ├── assets/            # walker, referensi, size check, prune
│   ├── scan/              # gabungan + skor
│   └── report/            # output teks (lipgloss) dan JSON
├── npm/                   # wrapper npx
├── testdata/              # fixture React + CSS variables, golden JSON
└── .goreleaser.yaml
```

## 9. Distribusi

- **GoReleaser** membangun binary untuk Linux, macOS, dan Windows (amd64 dan arm64).
- **Paket npm `scrapfox`** berisi wrapper yang memilih binary sesuai platform. Pengguna cukup menjalankan `npx scrapfox scan`.
- **GitHub Action** sederhana yang menjalankan `scrapfox scan --json --min-score 80`.

## 10. Metrik Keberhasilan

### Kualitas (sebelum rilis)

- Tingkat false positive pada fixture dan 5 repo nyata di bawah 10% untuk deteksi unused.
- Rekomendasi ΔE yang disetujui manual di atas 90%, dinilai dari sampel 50 temuan.
- Waktu scan repo dengan 5.000 file di bawah 2 detik di laptop biasa.
- Formula skor sudah dikalibrasi di minimal 5 repo nyata, termasuk satu proyek Tailwind dengan palet default.

### Adopsi (setelah 3 bulan)

- 100+ stars di GitHub.
- Ada minimal 1 pengguna eksternal yang memasang GitHub Action.
- Ada minimal 1 issue atau PR dari orang di luar tim.

## 11. Risiko dan Mitigasi

| Risiko | Dampak | Mitigasi |
| --- | --- | --- |
| False positive asset unused | Aset yang masih dipakai ikut dipindahkan | Status "possibly unused", prune hanya ke trash, `--ignore`, dan guard git |
| Rekomendasi warna mengubah tampilan | Tampilan berubah tanpa disadari | Threshold ΔE, diff sebelum tulis, default read-only |
| Parsing CSS tidak mencakup semua sintaks | Token tidak terbaca | Batasi scope ke `:root` dan `@theme`, dokumentasikan batasannya |
| Tool dianggap duplikat stylelint atau PurgeCSS | Adopsi rendah | Tabel perbandingan jujur di README, dan tekankan kombinasi fitur |
| Nama mirip dengan web scraper | Salah paham fungsi | Tagline dan README menjelaskan fungsi secara langsung |
| Proyek Tailwind dengan palet default dapat skor rendah | Dianggap tidak adil | Violation tetap sesuai tujuan konsistensi, dan kalibrasi memasukkan kasus ini |
| Skor tidak mencerminkan kondisi repo | Kepercayaan pengguna turun | Kalibrasi di repo nyata, dan skor tidak jadi headline di v0.1 |
| Cakupan terlalu besar untuk dua orang | Rilis mundur | Scope v0.1 dibatasi, dan fitur tambahan masuk v0.2 |
| CIELAB dan parsing memakan waktu | Jadwal molor | Tes dengan nilai referensi dari sumber standar, CIE76 dulu sebelum CIEDE2000 |

## 12. Roadmap

Dengan asumsi 12 jam per hari untuk dua orang, total 14 hari kerja (336 jam gabungan). Scope v0.1 tetap penuh sesuai bagian 4 dan 6.

### Definition of done per fitur

- **`tokens`:** keempat golden test di `testdata/` lulus, yaitu warna dengan padanan, spacing dengan padanan, violation tanpa saran, dan hasil `assets` saja. Fix dengan `--write` menolak berjalan di repo kotor tanpa `--force`.
- **`assets`:** deteksi unused dan possibly unused, oversized, `--ignore`, `--prune` ke trash dengan `meta.json`, serta `trash list` dan `trash clean` lulus tes di fixture.
- **`scan`:** skor dan `score_breakdown` sesuai formula 6.3, `--min-score` mengembalikan exit code yang benar, dan output `--json` cocok dengan golden test.

### Jadwal

- **Hari 1–2:** repo, LICENSE (MIT), CONTRIBUTING, kunci `internal/model`, golden test pertama, setup cobra.
- **Hari 3–7:** paralel. A mengerjakan `tokens` (parser, scanner, CIELAB, ΔE, normalisasi spacing, `--fix` dengan diff, `--write` dengan guard git). B mengerjakan `assets` (deteksi, oversized, `--ignore`, `--prune`, `meta.json`, `trash list`, `trash clean`) dan `report`.
- **Hari 7 (checkpoint):** `tokens` dan `assets` harus lulus golden test. Jika belum, A dan B memutuskan bersama apa yang dikurangi dari hari 8–9. Jam tidak boleh ditambah diam-diam.
- **Hari 8–9:** `scan` dan skor, `--min-score`, integrasi kedua fitur, fixture React lengkap.
- **Hari 9–11:** kumpulkan repo untuk kalibrasi mulai hari 9, lalu jalankan scan dan sesuaikan bobot formula. Perbaikan bug.
- **Hari 12:** GoReleaser (Linux dan macOS, amd64 dan arm64), npm wrapper, GitHub Action.
- **Hari 13:** README dengan tabel perbandingan dan demo GIF.
- **Hari 14:** buffer dan rilis. Tidak ada fitur baru di hari ini.

### Checkpoint harian

- Lima belas menit setiap pagi: apa yang selesai kemarin, apa yang diblokir, target hari ini.
- Commit kecil dan sering, supaya review dan deteksi bug lebih cepat.

### Metrik kalibrasi disesuaikan dengan jadwal

- Formula skor dikalibrasi minimal di **5 repo nyata**, termasuk satu proyek Tailwind dengan palet default. Ini tetap sesuai bagian 6.3 dan 10.
- Pengumpulan repo dimulai hari 9, karena kalibrasi adalah pekerjaan paling tidak pasti dalam jadwal.

### Catatan prioritas

Jika ada yang molor, urutan pengurangan yang disepakati adalah:

1. GitHub Action dipindah ke v0.2.
2. npm wrapper dipindah ke v0.2.
3. Demo GIF dipersingkat.

`tokens`, `assets`, dan `scan` tidak dikurangi.

### v0.2 (kandidat)

Laporan HTML, kompresi WebP via `cwebp` opsional, parsing `hsl()`, bungkus SVGO, dukungan Tailwind v3 config, dan kemungkinan MCP server tipis yang membungkus `scan` dan `tokens`.
