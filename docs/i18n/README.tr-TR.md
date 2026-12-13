# Open Code Review

Bu depo, [@oOSomnus](https://github.com/oOSomnus) tarafından sürdürülen [Open Code Review](https://github.com/alibaba/open-code-review) kişisel çatalıdır. Bir Git diff'ini okur, değişen kodu modele gönderir ve dosya ile satır numarası içeren inceleme yorumları yazdırır. Diff olmadan tüm dosyaları da inceleyebilir.

Alibaba deposu, bu çatalın eşitlediği kod ve geçmişin kaynağıdır; bu çatalın ikili dosyasının dağıtım yeri değildir.

Çeviriler: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## Neye ihtiyacınız var

- Bu depoya erişim ve çekebildiğiniz bir klon.
- Git 2.41 veya üzeri.
- CLI'yi derlemek için Go 1.26.10 veya üzeri.
- Unix'te Make. Windows'ta aşağıdaki `go` komutları Make olmadan çalışır.
- Bir model sağlayıcısı için API anahtarı ya da abonelik, veya mevcut bir Pi oturumu.

Yerleşik sağlayıcılarla CLI'yi derlemek ve çalıştırmak için Node.js ve npm gerekmez. Yalnızca isteğe bağlı Pi arka ucu için gerekir.

## Kurulum

Bu çatal npm paketi yayımlamaz. Kaynaktan derleyin:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` `PATH` içinde olmalıdır. Önünde başka bir `ocr` varsa aşağıdaki komutlar onu kullanır.

Hangi derlemenin çalıştığını doğrulayın:

```bash
ocr --version
```

`ocr --version` sürümü, commit'i, platformu ve derleme zamanını yazar. `ocr version` ayrıca upstream depo URL'sini yazar; o satır projenin kaynağını kaydeder, kurduğunuz ikiliyi ayırt etmez.

### Windows

Çalıştırılabilir dosyayı derleyip `PATH` içine koyun:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Model bağlama

```bash
ocr config provider
ocr config model
```

İlk komut sağlayıcıyı ve kimlik bilgilerini sorar; ikincisi modeli seçer. İkisi de `~/.opencodereview/config.json` dosyasına yazar ve kurulum sonunda bağlantıyı test eder.

### Pi sağlayıcılarını kullanma (isteğe bağlı)

Pi, kendi sağlayıcı kataloğu ve oturum açma yöntemleriyle gelen ayrı bir model arka ucudur. OCR onu yalnızca bir Pi sağlayıcısı seçtiğinizde kullanır.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` için Node.js 22.19 veya üzeri ve npm gerekir. `ocr pi login` kimlik bilgilerini Pi'nin agent dizininde (`~/.pi/agent` veya `PI_CODING_AGENT_DIR` ile adlandırılan dizin) saklar; mevcut Pi oturumu yeniden kullanılır. Model kimliğini `ocr pi models` listesinden seçin; komuta anahtar yapıştırmayın. Komutların tam listesi için [CLI referansına](pages/src/content/docs/en/cli-reference.md) bakın.

## Çalışma tezgahını kullanma

`ocr tui`, inceleme, tarama, oturumlar, raporlar ve sağlayıcı kurulumunu tek ekranda toplayan etkileşimli çalışma tezgahını açar:

```bash
ocr tui
```

Bağımsız `ocr`, argüman ve bayrak olmadan çalıştığında ve giriş ile çıkış gerçek terminaller olduğunda aynı tezgahı açar; `TERM=dumb` hariçtir. Giriş veya çıkış yönlendirilmişse eski davranış korunur ve yardım yazdırılır. Betikler `ocr review`, `ocr scan` gibi alt komutları açıkça çağırmaya devam etmelidir; bağımsız `ocr` bir betik giriş noktası değildir.

Tezgahta ok tuşlarıyla gezinin, Enter ile açın, Ctrl+K ile işlem arayın ve `q` ile çıkın. Ana ekranda Review changes, Scan files, Sessions, Reports, Providers & models gibi girişler bulunur.

Model çağırmadan çalışma alanı incelemesinin hangi dosyaları kapsayacağını görmek için:

```bash
ocr review --preview
```

## Kodu inceleme

Bir Git deposuna girin ve çalıştırın:

```bash
ocr review
```

Bu, hazırlanmış, hazırlanmamış ve izlenmeyen değişiklikleri inceler. Diğer yaygın biçimler:

```bash
ocr review --from main                 # main'den bu yana bu dal
ocr review --commit abc123             # tek commit
ocr scan                               # diff gerekmeden tüm dosyalar
ocr scan --path src                    # tek dizin
ocr review --format json --output out.json
```

Yarıda kalan incelemeyi sürdürmek için:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Upstream dağıtımı

npm paketi, Homebrew formülü, kurulum betikleri, yeniden kullanılabilir GitHub Action ve yayımlanmış editör eklentileri Alibaba upstream derlemesini kurar, bu çatalı değil:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Upstream sürümünü istediğinizde kullanabilirsiniz; bu çatalın kodu gerekiyorsa kullanmayın. Upstream belge sitesi <https://open-codereview.ai> adresindedir.

## Belgeler

Site kaynakları bu depoda:

- [Kurulum](pages/src/content/docs/en/installation.md)
- [Hızlı başlangıç](pages/src/content/docs/en/quickstart.md)
- [Yapılandırma](pages/src/content/docs/en/configuration.md)
- [CLI referansı](pages/src/content/docs/en/cli-reference.md)
- [İnceleme kuralları](pages/src/content/docs/en/review-rules.md)
- [Entegrasyonlar](pages/src/content/docs/en/integrations/coding-agents.md)
- [SSS](pages/src/content/docs/en/faq.md)

Siteyi yerelde derlemek için [pages/README.md](pages/README.md) dosyasına bakın. Genel sitenin dağıtımı yalnızca upstream depoyla sınırlıdır; bu çatal site yayımlamaz.

## Lisans

Apache-2.0. [LICENSE](LICENSE) dosyasına bakın.
