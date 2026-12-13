# Open Code Review'a katkıda bulunma

Bu depo, [alibaba/open-code-review](https://github.com/alibaba/open-code-review) deposunun kişisel bir fork'udur. Geliştirme, issue'lar ve pull request'ler burada, `oOSomnus/open-code-review` deposunda yapılır. Alibaba deposu, bu fork'un senkronize ettiği upstream kaynaktır; katkı hedefi değildir.

[English](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | Türkçe | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## Başlamadan önce

Bu fork, bakımcı ekibi olan açık bir katkı ortamı değildir. Yazma erişimi yalnızca sahibin verdiği kişilerle sınırlıdır ve değişiklikleri sahip inceler ve birleştirir. Erişiminiz yoksa ancak bir sorun bildirmek veya değişiklik önermek istiyorsanız, bu depoda issues etkinse bir issue açın ya da zaten paylaştığınız bir kanaldan sahiple iletişime geçin. Bildirimi upstream'de açmayın: Alibaba bakımcıları bu fork'un sorunlarını izlemez.

Upstream deposunu okumak, klonlamak veya indirmek sorun değildir. Ona dal, issue veya pull request göndermek bu iş akışının parçası değildir.

## Davranış kuralları

Katılım, saygılı ve taciz içermeyen bir ortam gerektirir. İnsanları değil, kodu eleştirin. Bkz. [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md).

## Geliştirme kurulumu

### Ön koşullar

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) Unix'te; Windows'ta Make yoksa `go` komutlarını doğrudan kullanın.

`pages/` altındaki web sitesi ayrıca Node.js 24 LTS ve npm gerektirir. CLI'nin kendisi, isteğe bağlı Pi model arka ucunu kullanmadığınız sürece Node.js gerektirmez.

### Kaynağı edinme

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build`, `dist/opencodereview` dosyasını üretir (Windows'ta `dist/opencodereview.exe`). Fork npm paketi yayımlamaz, bu nedenle kendi yerel kopyanızı test etmeniz gerektiğinde upstream npm paketini kurmayın.

### Satır sonları

Depo LF satır sonlarını zorunlu kılar. Git'i commit sırasında normalleştirecek şekilde ayarlayın:

```bash
git config core.autocrlf input
```

Bir değişiklik CRLF getiriyorsa `git add --renormalize .` komutunu çalıştırın ve sonucu commit'leyin.

## Günlük geliştirme

### Dallanma

Her değişikliğe upstream'den değil, fork'un `main` dalından başlayın:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

Çalışma dallarını `origin`'e gönderin ve tabanı `oOSomnus/open-code-review:main` olan pull request'ler açın.

Önekler değişikliğin türünü belirtir ve bir CI kapısı değil, bir gelenektir:

| Önek | Amaç |
| --- | --- |
| `feat/` | Yeni özellik |
| `fix/` | Hata düzeltmesi |
| `docs/` | Yalnızca dokümantasyon |
| `refactor/` | Kod yeniden düzenleme (davranış değişikliği yok) |
| `test/` | Test ekleme veya güncelleme |
| `chore/` | Derleme, CI veya araç değişiklikleri |

### Commit mesajları

Commit mesajlarını İngilizce yazın. [Conventional Commits](https://www.conventionalcommits.org/) biçimi önerilir:

```
<type>(<scope>): <short summary>

[optional body]
```

Örnekler:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy` pull request başlığını ve gövdesi dahil her commit mesajını denetler. `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]` veya bir `skip-checks: true` satırı eklemeyin. Bir hatayı başlığı düzenleyerek ya da ilgili commit'leri yeniden yazarak düzeltin; sonraki temiz bir commit önceki ihlali ortadan kaldırmaz. Pull request açıklamaları denetlenmez.

### Doğrulama

Değişiklikle eşleşen kontrolleri çalıştırın. Go kodu için:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage`, CI'da kullanılan %90 toplam kapsam eşiğini uygular. Web sitesi için, `pages/` dizininden:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Yalnızca dokümantasyon değişiklikleri Go CI işini çalıştırmaz, çünkü `ci.yml` Markdown yollarını yok sayar. Tetikleme yolları eşleştiğinde GitHub diğer iş akışlarını yine de çalıştırır; buna çeviri ve bağlantı kontrolleri de dahildir. İnceleme talep etmeden önce aşağıda listelenen ilgili yerel kontrolleri çalıştırın.

### Lisans başlıkları

Her kaynak dosya (`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`) bir SPDX başlığı gerektirir. Dosyaları oluşturduktan sonra şunu çalıştırın:

```bash
make license-add
```

### Kod stili

- `make check` dosyaları yerinde biçimlendirir ve düzenler; önce ayrı biçimlendirme araçları çalıştırmayın.
- Kaynak dosyalar İngilizce yazılır. `make english-check`, belgelenmiş muafiyet işaretleri dışındaki ASCII olmayan harfleri reddeder.
- `internal/llm/providers.go` içindeki sağlayıcı ön ayarlarını değiştirdikten sonra `go generate ./internal/llm` komutunu çalıştırın ve üretilen iki dosyayı da commit'leyin.
- Yalnızca kodun ifade edemediği kısıtlar hakkında yorum yapın. Değişikliği anlatmayın, upstream issue numaralarından alıntı yapmayın veya yer tutucu bırakmayın.

### Testler

Davranış değişiklikleri için test ekleyin. Bir hata düzeltmesi, düzeltmeden önce başarısız olan ve sonrasında geçen bir test gerektirir. `LC_ALL=C` ayarlandığından emin olmak için doğrudan `go test` yerine `make test` çalıştırın.

## Fork'u upstream ile senkronize tutma

Bu adımlar bakımcı işlemleridir. Upstream'den okur ve yalnızca bu fork'a yazar.

### Tam senkronizasyon

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

`git remote add` satırını yalnızca `upstream` adlı bir remote yoksa çalıştırın. Bir `upstream` remote'u varsa ancak Alibaba deposu dışında bir yeri gösteriyorsa durun ve bunu bilinçli olarak düzeltin; remote'ları körü körüne üzerine yazmayın.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

`git merge-base --is-ancestor upstream/main HEAD` başarılı olursa fork upstream `main` dalını zaten içeriyor demektir; boş bir pull request açmayın. Aksi halde birleştirin ve çakışmaları elle çözün:

```bash
git merge --no-ff upstream/main
```

Fork'a özgü davranışı ve giriş noktalarını koruyun, hâlâ geçerli olan upstream düzeltmelerini alın. Birleştirme güvenli biçimde çözülemiyorsa kısmi bir sonucu göndermek yerine `git merge --abort` çalıştırın. Pull request'te upstream commit'ini, çakışma kararlarını ve doğrulamayı kaydedin.

Upstream merge commit'leri içeren bir pull request, commit ataları korunarak birleştirilmelidir. Squash veya rebase yapmayın, aksi halde sonraki senkronizasyon aynı upstream commit'lerini yeniden getirir. Depo yalnızca squash veya rebase birleştirmelerine izin veriyorsa, senkronizasyon pull request'ini sahibin ataları koruyan bir yöntemle birleştirmesi için bırakın; doğrudan `main` dalına göndermeyin.

### Tek bir özelliği taşıma

Ayrı bir konu dalı kullanın ve özelliği uygulayan commit'lere cherry-pick yapın:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

Commit'leri bağımlılık sırasına göre seçin ve bir merge commit'inin ana ebeveynini tahmin etmeyin. Bağımlılıkları veya bir değişikliğin zaten mevcut olup olmadığını belirleyemiyorsanız durun ve önce `git log` ile upstream diff üzerinden izleyin. Kaynak commit'in kaydedilmesi için `-x` seçeneğini koruyun. Çakışmaları yukarıdaki gibi çözün, güvenli biçimde çözülemeyen bir çakışmada `git cherry-pick --abort` kullanın.

Yalnızca konu dalını gönderin, asla upstream'i veya etiketlerini göndermeyin:

```bash
git push --no-follow-tags -u origin HEAD
```

Fork'un yayımlanmış `main` dalını yeniden yazmayın.

## Dokümantasyon

### Dosyalar ve çeviriler

| Dosya grubu | Amaç |
| --- | --- |
| `README.md` ve `docs/i18n/README.*.md` | Kısa giriş noktası ve dokuz çevirisi |
| `CONTRIBUTING.md` ve `docs/i18n/CONTRIBUTING.*.md` | Bu kılavuz ve sekiz çevirisi |
| `pages/src/content/docs/<locale>/` | Dokümantasyon sitesi: İngilizce artı `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi` ve `id` için İngilizce kullanılır |
| `pages/src/i18n/<locale>.ts` | Çevrilmiş etiketler dahil site arayüzü metinleri |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | Yayımlanan davranışı açıklayan entegrasyon kılavuzları |

Tüm README çevirileri `README.md` ile aynı başlık yapısını korumalıdır; bloklayıcı `readmes` kontrolü başlık yapısını karşılaştırır. Kod bloklarını, komutları, yolları ve bağlantı hedeflerini diller arasında aynı tutun; yalnızca düzyazıyı çevirin. Site dokümantasyon sayfaları, başlık metni çevrildiğinde `{#id}` sözdizimiyle İngilizce çapa ID'lerini korumalıdır.

### Dokümantasyon ne zaman güncellenir

| Değişiklik | Güncellenecek |
| --- | --- |
| Fork iş akışı, katkı politikası veya depo yapılandırması | Bu kılavuz, sekiz çevirisi ve sitenin `contributing` sayfası |
| Kurulum, ilk çalıştırma yolu veya kök README | `README.md`, dokuz çevirisi ve `pages/src/content/docs/` altındaki etkilenen site sayfaları |
| CLI komutu, bayrak, yapılandırma anahtarı veya çıktı | Bunu belgeleyen site konuları (`cli-reference`, `configuration`, `quickstart`, `faq` ve entegrasyon sayfaları) ve bunu kullanan her örnek |
| Dağıtım veya destek bağlantılarına dokunan upstream senkronizasyonu | Her URL'yi yeniden kontrol edin: Alibaba bağlantısını yalnızca upstream kaynak, upstream sürümler veya upstream geçmişi anlamına geldiği yerde tutun ve asla bu fork'un kurulum veya destek kanalı olarak kullanmayın |

Upstream dağıtım kanalları kullanılabilir durumda kalır. npm, Homebrew, upstream kurulum betikleri, upstream yeniden kullanılabilir Action ve yayımlanmış editör uzantıları Alibaba derlemesini kurar, bu fork'u değil. Bunları upstream seçenekleri olarak tanımlayın ve fork'un ikili dosyasını edinme yolu olarak sunmayın.

## Pull request gönderme

1. Her pull request'te tek bir mantıksal değişiklik tutun.
2. Neyin değiştiğini ve nedenini açıklayın; kapsam değişirse açıklamayı güncelleyin.
3. Değişikliği kapsayan kontrolleri çalıştırın.
4. İlgili issue'lar varsa bağlantı verin.
5. Pull request şablonunu doldurun; AI çalışmaya yardımcı olduysa AI açıklamasını da ekleyin.

Commit mesajlarıyla aynı Conventional Commits biçiminde bir başlık kullanın:

```
feat(viewer): add session search
```

Bu depodaki pull request'leri sahip inceler. Garantili bir inceleme süresi yoktur ve yükseltme yapılabilecek ayrı bir bakımcı ekibi yoktur.

## AI destekli geliştirme

AI veya LLM araçlarını kullanmak serbesttir. İncelenmemiş model çıktısı kabul edilmez. AI bir rol oynadıysa şu kurallara uyun:

1. İlk issue'da veya pull request'te AI/LLM kullandığınızı, kullandığınız araçları veya modelleri adlandırarak açıklayın.
2. Modelin yazdığı her satırı ve neyi değiştirdiğini anlayın.
3. İnceleme talep etmeden önce AI tarafından üretilen tüm kodu, metni ve diğer içeriği gözden geçirin.
4. Tekrarlanan `AI generated -> fixed -> fixed -> fixed` döngüleri göndermeyin; önce sonucu temizleyin.
5. İnceleyenin sorularını kendiniz yanıtlayın. AI ifadeleri çevirebilir veya düzeltebilir, ancak açıklama size ait olmalıdır.
6. Commit'leri `Assisted-by`, `Co-developed-by` veya benzeri trailer'lar dahil olmak üzere AI/LLM'e atfetmeyin.
7. Commit mesajlarını kısa tutun; önemli bağlamı pull request açıklamasına koyun.
8. Bu kurallara uyamıyorsanız değişikliği göndermeyin.

## Lisans

Katkıda bulunarak, katkılarınızın [Apache License 2.0](../../LICENSE) kapsamında lisanslandığını kabul edersiniz.
