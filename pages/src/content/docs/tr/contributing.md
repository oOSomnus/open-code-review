---
title: Katkıda bulunma
sidebar:
  order: 13
---

Bu site, `oOSomnus/open-code-review` adresindeki kişisel forka aittir. Geliştirme, sorunlar ve çekme istekleri orada gerçekleşir. Alibaba deposu, forkun senkronize olduğu üst kaynaktır; bu forkun sorunlarını bildireceğiniz yer değildir.

## Kimler katkıda bulunabilir {#who-can-contribute}

Yazma erişimi, sahibinin izin verdiği kişilerle sınırlıdır. Erişiminiz yoksa bu depoda sorunlar etkinse bir sorun açın veya zaten paylaştığınız bir kanaldan sahibiyle iletişime geçin. Bildirimi üst projeye açmayın.

## Değişiklikler nereye gider {#where-changes-go}

- `origin/main` dalından dallanın ve çekme isteklerini `oOSomnus/open-code-review:main` hedefine açın.
- Her çekme isteğinde tek bir mantıksal değişiklik tutun; neyin neden değiştiğini açıklayın.
- Depo kılavuzundaki AI açıklama ve inceleme kurallarına uyun.

Commit kontrolleri, lisans başlıkları ve üst proje senkronizasyon süreci dahil olmak üzere kanonik iş akışı [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md) dosyasındadır.

## Geliştirme ve üst proje senkronizasyonu {#development-and-upstream-sync}

Günlük çalışma forkun `main` dalından başlar. Üst projeyi senkronize etmek ayrı bir bakımcı işlemidir: `alibaba/open-code-review` deposunu çekin, bilinçli olarak birleştirin veya cherry-pick yapın ve üst commit'i çekme isteğine kaydedin. Üst projeye veya etiketlerine göndermeyin ve forkun yayımlanmış `main` dalını yeniden yazmayın.

## Kontroller {#checks}

Go değişiklikleri için `make check`, `make test` ve `make build` çalıştırın. Site değişiklikleri için `pages/` dizininde `npm run typecheck`, `npm test` ve `npm run build` çalıştırın. Yalnızca belge amaçlı Markdown değişiklikleri Go CI işini çalıştırmaz; ancak çeviri ve bağlantı iş akışları yolları eşleştiğinde yine çalışır.

## Çeviriler {#translations}

README çevirileri `README.md` ile aynı başlık yapısını korumalıdır. Site sayfaları, bir başlık çevrildiğinde `{#id}` ile İngilizce başlık kimliklerini korur ve `vi` ile `id` belge sayfalarında İngilizceye döner. Etkilenen çevirileri İngilizce kaynakla aynı değişiklikte güncelleyin.

## Ayrıca bakın {#see-also}

- [Mimari](../architecture/) — inceleme hattının arkasındaki zihinsel model.
- [Araçlar](../tools/) — yerleşik araçlar ve nasıl kaydedildikleri.
- [Yükleme](../installation/) — bu forklu kaynaktan derleyin.
