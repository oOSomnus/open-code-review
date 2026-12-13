# Open Code Review

Ini adalah fork pribadi dari [Open Code Review](https://github.com/alibaba/open-code-review) yang dikelola oleh [@oOSomnus](https://github.com/oOSomnus). Alat ini membaca diff Git, mengirim kode yang berubah ke sebuah model, lalu mencetak komentar tinjauan beserta nama file dan nomor baris. Alat ini juga dapat meninjau seluruh file, dengan atau tanpa diff.

Repositori Alibaba adalah sumber upstream yang disinkronkan oleh fork ini. Repositori itu bukan sumber biner fork ini.

Terjemahan: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## Yang Anda Butuhkan

- Akses ke repositori ini, melalui klon yang dapat Anda tarik (pull).
- Git 2.41 atau lebih baru.
- Go 1.26.10 atau lebih baru, untuk membangun CLI.
- Make di Unix. Di Windows, perintah `go` di bawah ini berfungsi tanpa Make.
- Kunci API atau langganan untuk penyedia model, atau login Pi yang sudah ada.

Node.js dan npm tidak diperlukan untuk membangun atau menjalankan CLI dengan penyedia bawaan. Backend Pi yang opsional membutuhkannya.

## Instalasi

Fork ini tidak menerbitkan paket npm. Bangun dari sumber:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` harus ada di `PATH` Anda. Jika `ocr` lain muncul lebih dulu, perintah di bawah ini akan memakainya.

Periksa build mana yang sedang Anda jalankan:

```bash
ocr --version
```

`ocr --version` mencetak versi, commit, platform, dan tanggal build. `ocr version` juga mencetak URL repositori upstream; baris itu mencatat dari mana proyek ini berasal, bukan biner yang Anda pasang.

### Windows

Bangun executable dan letakkan di `PATH`:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Menghubungkan Model

```bash
ocr config provider
ocr config model
```

Perintah pertama meminta penyedia dan kredensialnya. Perintah kedua memilih model. Keduanya menyimpan ke `~/.opencodereview/config.json`, dan proses penyiapan menguji koneksi saat selesai.

### Menggunakan penyedia Pi (opsional)

Pi adalah backend model terpisah yang membawa katalog penyedia dan login sendiri. OCR hanya menggunakannya saat Anda memilih penyedia Pi.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` membutuhkan Node.js 22.19 atau lebih baru dan npm. `ocr pi login` menyimpan kredensial di direktori agen Pi (`~/.pi/agent`, atau direktori yang ditunjuk oleh `PI_CODING_AGENT_DIR`), sehingga login Pi yang sudah ada akan digunakan ulang. Pilih ID model dari `ocr pi models`; jangan menempelkan kunci ke dalam perintah. Lihat [Referensi CLI](../../pages/src/content/docs/en/cli-reference.md) untuk daftar lengkap perintah `ocr pi`.

## Menggunakan Workbench

`ocr tui` membuka workbench interaktif untuk tinjauan, pemindaian, sesi, laporan, dan penyiapan penyedia:

```bash
ocr tui
```

`ocr` polos membuka workbench yang sama bila tidak memiliki argumen, tidak memiliki flag, serta input dan output keduanya berupa terminal sungguhan, kecuali `TERM` bernilai `dumb`. Input atau output yang dialihkan mempertahankan perilaku lama dan mencetak bantuan. Skrip harus tetap memanggil subperintah eksplisit seperti `ocr review` dan `ocr scan`; `ocr` tanpa argumen bukan titik masuk untuk skrip.

Di workbench, gunakan tombol panah untuk berpindah, Enter untuk membuka, Ctrl+K untuk mencari operasi, dan `q` untuk keluar. Layar utama mencantumkan Review changes, Scan files, Sessions, Reports, Providers & models, dan alat lainnya.

Untuk melihat file mana saja yang akan disertakan dalam tinjauan workspace tanpa memanggil model:

```bash
ocr review --preview
```

## Meninjau Kode

Buka repositori Git dan jalankan:

```bash
ocr review
```

Perintah itu meninjau perubahan yang di-stage, belum di-stage, dan belum dilacak. Bentuk umum lainnya:

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

Untuk melanjutkan tinjauan yang terhenti:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Distribusi Upstream

Paket npm, formula Homebrew, skrip instalasi, GitHub Action yang dapat digunakan ulang, dan ekstensi editor yang diterbitkan semuanya memasang build upstream Alibaba, bukan fork ini:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Semuanya berguna saat Anda menginginkan rilis upstream. Jangan gunakan jika Anda membutuhkan kode fork ini. Situs dokumentasi upstream adalah <https://open-codereview.ai>.

## Dokumentasi

Sumber situs berada di repositori ini:

- [Instalasi](../../pages/src/content/docs/en/installation.md)
- [Mulai cepat](../../pages/src/content/docs/en/quickstart.md)
- [Konfigurasi](../../pages/src/content/docs/en/configuration.md)
- [Referensi CLI](../../pages/src/content/docs/en/cli-reference.md)
- [Aturan tinjauan](../../pages/src/content/docs/en/review-rules.md)
- [Integrasi](../../pages/src/content/docs/en/integrations/coding-agents.md)
- [FAQ](../../pages/src/content/docs/en/faq.md)

Untuk membangun situs secara lokal, lihat [pages/README.md](../../pages/README.md). Deployment situs publik terbatas pada repositori upstream; fork ini tidak menerbitkannya.

## Lisensi

Apache-2.0. Lihat [LICENSE](../../LICENSE).
