---
title: Hızlı başlangıç
sidebar:
  order: 3
---

İlk kod incelemenizi birkaç dakika içinde çalıştırın.

## Ön koşullar {#prerequisites}

- **Git ≥ 2.41**
- **Go ≥ 1.26.10**, bu forklu kaynaktan derlemek için.
- **Bir LLM API anahtarı veya mevcut bir Pi oturumu** — [Görev devri modunu](../integrations/delegate/) kullanmıyorsanız gerekir; o modda modeli ana ajan sağlar.

Node.js ve npm yerleşik sağlayıcılar için gerekmez. Yalnızca isteğe bağlı Pi arka ucu için gerekir.

## Adım 1 — CLI'yi yükleyin {#step-1-install-the-cli}

Bu fork npm'de yayımlanmaz. Kaynaktan derleyin:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

```bash
ocr --version
```

> Windows derlemesi, güncelleme adımları ve farklı bir derleme yükleyen Alibaba üst dağıtım kanalları için [Yükleme](../installation/) sayfasına bakın.

## Adım 2 — Bir LLM yapılandırın {#step-2-configure-an-llm}

> [Görev devri modunu](../integrations/delegate/) kullanıyorsanız (örneğin Claude Code içinde), modeli ana ajan sağlar; 4. adıma geçin.

```bash
ocr config provider
```

Bu komut yerleşik veya özel bir sağlayıcı seçmenizi, API anahtarını girmenizi ve modeli belirlemenizi sağlar. Ayarları yapılandırma dosyasına kaydeder, ardından uç noktayı doğrulamak için bir kez `ocr llm test` çalıştırır. Modeli daha sonra değiştirmek için:

```bash
ocr config model
```

### Alternatif: etkileşimsiz komut {#alternative-non-interactive-command}

CI veya TUI bulunmayan ortamlarda aynı yapılandırmayı doğrudan `ocr config set` ile yazın:

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## Adım 3 — Bağlantıyı sınayın {#step-3-test-connectivity}

```bash
ocr llm test
```

`no valid LLM endpoint configured` gibi bir hata alırsanız 2. adımdaki yapılandırmayı kontrol edin. 401 / 403, token'ın yanlış veya süresinin dolmuş olduğunu gösterir.

## Adım 4 — İlk incelemenizi çalıştırın {#step-4-run-your-first-review}

Herhangi bir Git deposuna geçip çalıştırın:

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> Tüm `ocr review` seçenekleri (eşzamanlılık, çıktı biçimi, çıktı hedefi, gereksinim bağlamı ve diğerleri) ile diğer alt komutlar için [CLI başvurusu](../cli-reference/) sayfasına bakın.

### Önce nelerin inceleneceğini görmek ister misiniz? {#want-to-see-what-would-be-reviewed-first}

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### Terminal arayüzünü mü tercih ediyorsunuz? {#prefer-a-terminal-ui}

`ocr tui`, Review changes, Scan files, Sessions, Reports ve Providers & models girişlerini tek ekranda sunan etkileşimli bir çalışma tezgâhı açar. `ocr` tek başına, bağımsız değişken ve seçenek olmadan çalıştırıldığında ve hem girdi hem çıktı terminal olduğunda aynı çalışma tezgâhı açılır; yeniden yönlendirilen akışlar bunun yerine yardım yazdırır. Betikler `ocr review` ve `ocr scan` komutlarını açıkça çağırmaya devam etmelidir. Tuşlar ve davranış için [CLI başvurusuna](../cli-reference/#ocr-tui) bakın.

### Sistemler için JSON çıktısı {#json-output-for-systems}

`--audience agent`, insanlara yönelik ilerleme arayüzünü gizler. Böylece stdout yalnızca JSON / son özeti içerir; çağıran ajan veya CI betiği için uygundur.

```bash
ocr review --format json --audience agent > review.json
```

## Ayrıca bakın {#see-also}

- [Yükleme](../installation/) — tüm yükleme yöntemleri ve OCR durum dizini.
- [Yapılandırma](../configuration/) — tüm ortam değişkenleri, yapılandırma anahtarları ve yerleşik sağlayıcılar.
- [CLI başvurusu](../cli-reference/) — tüm alt komutlar, seçenekler ve çıktı modları.
- [İnceleme kuralları](../review-rules/) — nelerin inceleneceğini özelleştirin.
- [Entegrasyonlar](../integrations/coding-agents/) — OCR'yi kodlama ajanınıza ekleyin veya [CI/CD](../integrations/ci/) içinde çalıştırın.
- [Sık sorulan sorular](../faq/) — bilinen hatalar ve çözümleri.
