# Berkontribusi pada OpenCodeReview

Repositori ini adalah fork pribadi dari [alibaba/open-code-review](https://github.com/alibaba/open-code-review). Pengembangan, issue, dan pull request terjadi di sini, di `oOSomnus/open-code-review`. Repositori Alibaba adalah sumber upstream yang disinkronkan oleh fork ini; repositori itu bukan tujuan kontribusi.

[English](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## Sebelum Memulai

Fork ini bukan tempat kontribusi terbuka dengan tim maintainer. Akses tulis dibatasi untuk orang yang telah diberi izin oleh pemilik, dan pemilik meninjau serta menggabungkan perubahan. Jika Anda tidak memiliki akses tetapi ingin melaporkan masalah atau menyarankan perubahan, gunakan issue jika repositori ini mengaktifkan issue, atau hubungi pemilik melalui saluran yang sudah Anda miliki bersama. Jangan membuka laporan di upstream: maintainer Alibaba tidak melacak masalah fork ini.

Membaca, meng-clone, atau mengunduh dari repositori upstream tidak masalah. Mendorong branch, issue, atau pull request ke sana bukan bagian dari alur kerja ini.

## Pedoman Perilaku

Partisipasi memerlukan lingkungan yang saling menghormati dan bebas pelecehan. Kritik kode, bukan orang. Lihat [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md).

## Persiapan Pengembangan

### Prasyarat

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) di Unix; di Windows, gunakan perintah `go` secara langsung jika Make tidak tersedia.

Situs web di `pages/` juga memerlukan Node.js 24 LTS dan npm. CLI sendiri tidak memerlukan Node.js kecuali Anda menggunakan backend model Pi opsional.

### Mengambil Sumber

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` menghasilkan `dist/opencodereview` (`dist/opencodereview.exe` di Windows). Fork ini tidak menerbitkan paket npm, jadi jangan memasang paket npm upstream saat Anda perlu menguji checkout Anda.

### Akhir Baris

Repositori memberlakukan akhir baris LF. Atur Git untuk menormalkan saat commit:

```bash
git config core.autocrlf input
```

Jika suatu perubahan memasukkan CRLF, jalankan `git add --renormalize .` dan commit hasilnya.

## Pengembangan Harian

### Membuat Branch

Mulai setiap perubahan dari `main` fork, bukan dari upstream:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

Dorong branch kerja ke `origin` dan buka pull request dengan base `oOSomnus/open-code-review:main`.

Prefiks menjelaskan jenis perubahan dan merupakan konvensi, bukan gerbang CI:

| Prefiks     | Tujuan                                |
| ----------- | ------------------------------------- |
| `feat/`     | Fitur baru                            |
| `fix/`      | Perbaikan bug                         |
| `docs/`     | Hanya dokumentasi                     |
| `refactor/` | Refaktor kode (tanpa perubahan perilaku) |
| `test/`     | Menambah atau memperbarui pengujian   |
| `chore/`    | Perubahan build, CI, atau perkakas    |

### Pesan Commit

Tulis pesan commit dalam bahasa Inggris. Bentuk [Conventional Commits](https://www.conventionalcommits.org/) direkomendasikan:

```
<type>(<scope>): <short summary>

[optional body]
```

Contoh:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` memeriksa judul pull request dan setiap pesan commit, termasuk isi pesan. Jangan sertakan `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]`, atau baris `skip-checks: true`. Perbaiki kegagalan dengan mengedit judul atau menulis ulang commit yang terdampak; commit bersih setelahnya tidak menghapus pelanggaran sebelumnya. Deskripsi pull request tidak diperiksa.

### Verifikasi

Jalankan pemeriksaan yang sesuai dengan perubahan. Untuk kode Go:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage` memberlakukan ambang cakupan total 90% yang digunakan CI. Untuk situs web, dari `pages/`:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Perubahan hanya dokumentasi tidak menjalankan job CI Go, karena `ci.yml` mengabaikan jalur Markdown. GitHub tetap menjalankan alur kerja lain saat jalur pemicunya cocok, termasuk pemeriksaan terjemahan dan tautan. Jalankan pemeriksaan lokal yang relevan yang tercantum di bawah sebelum meminta tinjauan.

### Header Lisensi

Setiap file sumber (`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`) memerlukan header SPDX. Setelah membuat file, jalankan:

```bash
make license-add
```

### Gaya Kode

- `make check` memformat dan merapikan di tempat; jangan menjalankan alat pemformatan terpisah terlebih dahulu.
- File sumber ditulis dalam bahasa Inggris. `make english-check` menolak huruf non-ASCII di luar penanda pengecualian yang didokumentasikan.
- Jalankan `go generate ./internal/llm` setelah mengubah preset provider di `internal/llm/providers.go`, dan commit kedua file yang dihasilkan.
- Beri komentar hanya tentang batasan yang tidak dapat diungkapkan oleh kode. Jangan menarasikan perubahan, mengutip nomor issue upstream, atau meninggalkan placeholder.

### Pengujian

Tambahkan pengujian untuk perubahan perilaku. Perbaikan bug memerlukan pengujian yang gagal sebelum perbaikan dan lulus setelahnya. Jalankan `make test` alih-alih `go test` langsung agar `LC_ALL=C` diatur.

## Menjaga Fork Tetap Sinkron dengan Upstream

Langkah-langkah ini adalah operasi maintainer. Langkah ini membaca dari upstream dan hanya menulis ke fork ini.

### Sinkronisasi Penuh

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

Jalankan baris `git remote add` hanya jika belum ada remote `upstream`. Jika remote `upstream` sudah ada tetapi mengarah ke tempat selain repositori Alibaba, berhenti dan perbaiki dengan sengaja; jangan menimpa remote secara membabi buta.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

Jika `git merge-base --is-ancestor upstream/main HEAD` berhasil, fork sudah berisi `main` upstream; jangan membuka pull request kosong. Jika tidak, merge dan selesaikan konflik secara manual:

```bash
git merge --no-ff upstream/main
```

Pertahankan perilaku dan titik masuk khusus fork, dan ambil perbaikan upstream yang masih berlaku. Jika merge tidak dapat diselesaikan dengan aman, jalankan `git merge --abort` alih-alih mendorong hasil yang belum selesai. Catat commit upstream, keputusan konflik, dan verifikasi di pull request.

Pull request yang berisi commit merge upstream harus digabungkan dengan leluhurnya tetap utuh. Jangan squash atau rebase, atau sinkronisasi berikutnya akan menampilkan commit upstream yang sama lagi. Jika repositori hanya mengizinkan merge squash atau rebase, biarkan pull request sinkronisasi untuk digabungkan oleh pemilik dengan cara yang mempertahankan leluhur; jangan mendorong langsung ke `main`.

### Mem-port Satu Fitur

Gunakan branch topik terpisah dan cherry-pick commit yang mengimplementasikan fitur:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

Pilih commit sesuai urutan dependensi dan jangan menebak parent utama dari commit merge. Jika Anda tidak dapat mengidentifikasi dependensi atau apakah suatu perubahan sudah ada, berhenti dan lacak melalui `git log` dan diff upstream terlebih dahulu. Pertahankan baris `-x` agar commit sumber tercatat. Selesaikan konflik seperti di atas, menggunakan `git cherry-pick --abort` ketika konflik tidak dapat diselesaikan dengan aman.

Dorong hanya branch topik, dan jangan pernah ke upstream atau tag-nya:

```bash
git push --no-follow-tags -u origin HEAD
```

Jangan menulis ulang `main` yang sudah dipublikasikan di fork.

## Dokumentasi

### File dan Terjemahan

| Kelompok file | Tujuan |
| --- | --- |
| `README.md` dan `docs/i18n/README.*.md` | Titik masuk singkat dan sembilan terjemahannya |
| `CONTRIBUTING.md` dan `docs/i18n/CONTRIBUTING.*.md` | Panduan ini dan delapan terjemahannya |
| `pages/src/content/docs/<locale>/` | Situs dokumentasi: bahasa Inggris plus `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi` dan `id` kembali ke bahasa Inggris |
| `pages/src/i18n/<locale>.ts` | String antarmuka situs, termasuk label yang diterjemahkan |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | Panduan integrasi yang menjelaskan perilaku yang dirilis |

Semua terjemahan README harus mempertahankan struktur judul yang sama dengan `README.md`; pemeriksaan pemblokiran `readmes` membandingkan kerangka judul. Pertahankan blok kode, perintah, jalur, dan target tautan tetap identik di semua bahasa; terjemahkan hanya prosa. Halaman dokumentasi situs harus mempertahankan ID anchor bahasa Inggris dengan sintaks `{#id}` saat teks judul diterjemahkan.

### Kapan Memperbarui Dokumentasi

| Perubahan | Perbarui |
| --- | --- |
| Alur kerja fork, kebijakan kontribusi, atau konfigurasi repositori | Panduan ini, delapan terjemahannya, dan halaman `contributing` situs |
| Instalasi, jalur pertama kali dijalankan, atau README root | `README.md`, sembilan terjemahannya, dan halaman situs yang terdampak di `pages/src/content/docs/` |
| Perintah CLI, flag, kunci konfigurasi, atau output | Topik situs yang mendokumentasikannya (`cli-reference`, `configuration`, `quickstart`, `faq`, dan halaman integrasi) serta contoh apa pun yang menggunakannya |
| Sinkronisasi upstream yang menyentuh tautan distribusi atau dukungan | Periksa ulang setiap URL: pertahankan tautan Alibaba hanya jika artinya sumber upstream, rilis upstream, atau riwayat upstream, dan jangan pernah sebagai kanal instalasi atau dukungan fork ini |

Kanal distribusi upstream tetap tersedia. npm, Homebrew, skrip instalasi upstream, Action yang dapat digunakan ulang dari upstream, dan ekstensi editor yang dirilis memasang build Alibaba, bukan fork ini. Jelaskan itu sebagai opsi upstream dan jangan menyajikannya sebagai cara mendapatkan binary fork ini.

## Mengirim Pull Request

1. Pertahankan satu perubahan logis per pull request.
2. Jelaskan apa yang berubah dan mengapa, dan perbarui deskripsi jika cakupannya bergeser.
3. Jalankan pemeriksaan yang mencakup perubahan.
4. Tautkan issue terkait jika ada.
5. Isi templat pull request, termasuk pengungkapan AI saat AI membantu pekerjaan.

Gunakan judul dengan bentuk Conventional Commits yang sama seperti pesan commit:

```
feat(viewer): add session search
```

Pemilik meninjau pull request di repositori ini. Tidak ada tenggat tinjauan yang dijamin, dan tidak ada tim maintainer terpisah untuk dieskalasi.

## Pengembangan dengan Bantuan AI

Menggunakan AI atau alat LLM diperbolehkan. Output model yang belum ditinjau tidak. Jika AI berperan, ikuti aturan berikut:

1. Ungkapkan di issue atau pull request awal bahwa Anda menggunakan AI/LLM, sebutkan alat atau model yang Anda gunakan.
2. Pahami setiap baris yang ditulis model dan apa yang diubahnya.
3. Tinjau semua kode, teks, dan konten lain yang dihasilkan AI sebelum meminta tinjauan.
4. Jangan mengirim siklus `AI generated -> fixed -> fixed -> fixed` berulang; bersihkan hasilnya terlebih dahulu.
5. Jawab pertanyaan peninjau sendiri. AI boleh menerjemahkan atau memperhalus kata-kata, tetapi penjelasannya harus dari Anda.
6. Jangan mengatribusikan commit ke AI/LLM, termasuk melalui `Assisted-by`, `Co-developed-by`, atau trailer serupa.
7. Jaga pesan commit tetap singkat; letakkan konteks penting di deskripsi pull request.
8. Jika Anda tidak dapat mengikuti aturan ini, jangan kirim perubahan tersebut.

## Lisensi

Dengan berkontribusi, Anda setuju bahwa kontribusi Anda dilisensikan di bawah [Apache License 2.0](../../LICENSE).
