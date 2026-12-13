---
title: Yükleme
sidebar:
  order: 4
---

Bu fork kaynaktan derlenir. npm paketi, Homebrew formülü, yükleme betikleri, GitHub sürümleri ve yayımlanmış editör eklentileri Alibaba üst projesine aittir; bu forkun kodunu içermezler. O derlemeyi tercih eden okurlar için aşağıdaki [Üst proje dağıtımı](#upstream-distribution-alibaba) bölümü bu kanalları kapsar.

## Kaynaktan derleme (fork) {#build-from-source-fork}

### Ön koşullar {#prerequisites}

- `oOSomnus/open-code-review` deposuna, klonlayıp güncelleyebildiğiniz bir kopya üzerinden erişim.
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix'te [Make](https://www.gnu.org/software/make/). Windows'ta doğrudan `go` ile derleyin.

CLI'yi derlemek için Node.js ve npm gerekmez. Yalnızca isteğe bağlı Pi model arka ucu veya belge sitesi için gerekir.

### Derleme {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build`, `dist/opencodereview` dosyasını yazar (Windows'ta `dist/opencodereview.exe`).

### Yükleme {#install}

Derlenen ikili dosyayı `PATH` üzerinde `ocr` adıyla kullanılabilir hale getirin:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` zaten `PATH` içinde değilse kabuk profilinize ekleyin. Windows'ta:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

Ardından `ocr.exe` dosyasını `PATH` içindeki bir dizine taşıyın.

### Güncelleme {#update}

Forkun `main` dalına dönün, güncelleyin, yeniden derleyin ve ikili dosyayı değiştirin:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`git pull --ff-only` başarısız olursa yerel `main` dallanmıştır. Yeniden derlemeden önce dal durumunu inceleyip çözün; gözden geçirmediğiniz çalışmayı sıfırlamayın.

### Başka bir platform için derleme {#build-for-another-platform}

```bash
make build-linux-amd64
make build-linux-arm64
make build-darwin-amd64
make build-darwin-arm64
make build-windows-amd64   # Windows (x86_64)
make build-windows-arm64   # Windows (ARM64)
make build-all             # all six at once
make sha256sum             # also produce sha256sum.txt
```

`make dist`, `clean → build-all → sha256sum` adımlarını çalıştırır ve ikili dosyaların yanına bir `VERSION` dosyası yazar.

### Testleri çalıştırma {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## Üst proje dağıtımı (Alibaba) {#upstream-distribution-alibaba}

Bu bölümdeki hiçbir yöntem bu forklu yüklemez. Bu kanallar Alibaba üst projesini indirir veya derler; dolayısıyla bu deponun değil, onların sürümü, varsayılanları, güncelleme davranışı ve imzalaması geçerlidir.

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

Sarmalayıcı arka planda npm kayıt defterini kontrol eder ve varsayılan olarak kendini günceller; kontroller arasında 18 dakikalık bekleme vardır. `OCR_UPDATE_INTERVAL` (dakika) ile ayarlayın veya şununla kapatın:

```bash
export OCR_NO_UPDATE=1
```

Üst paketi kaldırmak için:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew (macOS / Linux) {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### Yükleme betiği (curl | sh) {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Betik, üst projenin GitHub sürüm ikili dosyası indirmesini sağlama toplamı doğrulamasıyla sarar. Üç ortam değişkenini destekler:

| Değişken | Varsayılan | Amaç |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | İkili dosyanın yerleştirileceği dizin. |
| `OCR_VERSION` | son üst proje sürümü | Bir üst proje sürüm etiketine sabitleme (ör. `v1.2.3`). |
| `OCR_GITHUB_MIRROR` | *(ayarlanmamış)* | İkili dosyayı ve sağlama toplamını bir GitHub ayna alan adı üzerinden indirme (ör. `gh-proxy.com`). |

Bu üst proje betiği `darwin` ve `linux` üzerinde `amd64` / `arm64` destekler. Windows'ta üst projenin PowerShell yükleyicisini kullanın:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

`$env:OCR_INSTALL_DIR`, `$env:OCR_VERSION` ve `$env:OCR_GITHUB_MIRROR` aracılığıyla aynı değişkenleri destekler. Varsayılan konumu `%LOCALAPPDATA%\Programs\ocr` dizinidir.

#### GitHub aynası kullanma {#using-a-github-mirror}

Ayna alan adı, üst proje yükleyicisinin sürüm ikili dosyasını ve sağlama toplamını GitHub'ın yavaş olduğu yerlerde almasını sağlar:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

Değer yalnızca alan adı olmalıdır: `https://` şeması veya sonda eğik çizgi bulunmamalıdır. Ayna bir yol öneki olarak kullanılır, bu nedenle ikili dosya `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…` adresinden gelir; alan adını değiştiren aynalar eşleşmez. Sürüm çözümlemesi yine doğrudan GitHub API'sini çağırır; bunu atlamak için `OCR_VERSION` sabitleyin.

> **Güvenlik notu:** Ayna üçüncü taraf bir hizmettir. Ayna modunda hem ikili dosya hem de `sha256sum.txt` sağlama toplamı o hizmetten gelir; kötü niyetli bir ayna, eşleşen sağlama toplamıyla değiştirilmiş bir ikili dosya sunabilir. Aynaya güvenemediğinizde [sürümler sayfasındaki](https://github.com/alibaba/open-code-review/releases) üst proje `sha256sum.txt` dosyasıyla doğrulayın.

### GitHub Release ikili dosyası {#github-release-binary}

Üst proje macOS, Linux ve Windows için statik ikili dosyalar yayımlar:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

Her sürüm ayrıca `sha256sum.txt` yayımlar:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

Windows varlıkları için URL'yi `opencodereview-windows-amd64.exe` veya `opencodereview-windows-arm64.exe` ile değiştirin.

## Yüklemeyi doğrulama {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version`, projenin nereden geldiğinin kaydı olarak `https://github.com/alibaba/open-code-review` adresini yazdırır. Bu, hangi ikili dosyayı yüklediğinizi kanıtlamaz; bunun için `ocr --version` çıktısındaki derleme tarihini ve commit'i kullanın.

"command not found" hatası alırsanız yükleme dizininin `PATH` içinde olduğunu kontrol edin:

```bash
echo "$PATH"
```

## Kabuk tamamlamasını etkinleştirme (isteğe bağlı) {#enable-shell-completion-optional}

`ocr`, bash, zsh, fish ve PowerShell için sekmeyle tamamlamayı destekler.

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

fish, PowerShell ve kalıcı kurulum yönergeleri için [CLI başvurusuna](../cli-reference/#ocr-completion) bakın.

## OCR durum verilerini nerede saklar? {#where-ocr-stores-state}

`OCR_HOME` ayarlanmamışsa veya boşsa CLI, `~/.opencodereview` dizinini kullanır. Başka bir dizin kullanmak için OCR'yi çalıştırmadan önce `OCR_HOME` değişkenini mutlak bir yola ayarlayın. macOS veya Linux'ta:

```bash
export OCR_HOME=/data/ocr
```

Mevcut veriler otomatik olarak taşınmaz. Geçiş yapmadan önce yapılandırmanızı ve oturumlarınızı kopyalayın.

| Yol | İçerik |
|---|---|
| `<storage>/config.json` | LLM uç noktası, dil ve telemetri yapılandırması (`ocr config set` ile yönetilir). |
| `<storage>/rule.json` | İsteğe bağlı genel inceleme kuralları. |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | Her inceleme oturumunun akış hâlindeki JSONL kaydı; `ocr viewer` kullanır. |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | Üst proje npm sarmalayıcısının yazdığı güncelleme kontrolü durumu. Statik ikili dosya bunları yazmaz. |
| `<repo>/.opencodereview/rule.json` | İsteğe bağlı proje inceleme kuralları — commit edilmesi güvenlidir. |

## Ayrıca bakın {#see-also}

- [Hızlı başlangıç](../quickstart/) — bir model yapılandırın ve ilk incelemenizi çalıştırın.
- [Yapılandırma](../configuration/) — OCR'nin dikkate aldığı tüm ortam değişkenleri ve yapılandırma anahtarları.
- [Katkıda bulunma](../contributing/) — bu forklu derleyin, test edin ve değişiklik gönderin.
