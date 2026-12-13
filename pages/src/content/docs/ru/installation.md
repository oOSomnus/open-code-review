---
title: Установка
sidebar:
  order: 4
---

Этот форк собирается из исходников. Пакет npm, формула Homebrew, установочные скрипты, релизы GitHub и опубликованные расширения редакторов принадлежат upstream-проекту Alibaba; в них нет кода этого форка. Раздел [Upstream-дистрибуция](#upstream-distribution-alibaba) ниже описывает их для тех, кому нужна именно та сборка.

## Сборка из исходников (форк) {#build-from-source-fork}

### Предварительные требования {#prerequisites}

- Доступ к `oOSomnus/open-code-review` — клон, из которого можно делать pull.
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) в Unix. В Windows собирайте напрямую через `go`.

Node.js и npm не нужны для сборки CLI. Они нужны только дополнительному бэкенду моделей Pi или сайту документации.

### Сборка {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build` создаёт `dist/opencodereview` (`dist/opencodereview.exe` в Windows).

### Установка {#install}

Положите собранный бинарный файл в `PATH` под именем `ocr`:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

Если `~/.local/bin` ещё не в `PATH`, добавьте его в профиль оболочки. В Windows:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

Затем переместите `ocr.exe` в каталог, который есть в `PATH`.

### Обновление {#update}

Вернитесь на `main` форка, обновите его, пересоберите и замените бинарный файл:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

Если `git pull --ff-only` завершается ошибкой, локальная ветка `main` разошлась с удалённой. Изучите её и устраните состояние ветки перед пересборкой; не сбрасывайте работу, которую вы не проверили.

### Сборка для другой платформы {#build-for-another-platform}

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

`make dist` выполняет `clean → build-all → sha256sum` и записывает файл `VERSION` рядом с бинарными файлами.

### Запуск тестов {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## Upstream-дистрибуция (Alibaba) {#upstream-distribution-alibaba}

Ничто в этом разделе не устанавливает данный форк. Эти каналы скачивают или собирают upstream-проект Alibaba, поэтому вместо поведения этого репозитория действуют его версия, значения по умолчанию, порядок обновления и подписи.

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

Обёртка в фоне проверяет реестр npm и по умолчанию обновляет себя, выдерживая 18-минутную паузу между проверками. Настройте её через `OCR_UPDATE_INTERVAL` (в минутах) или отключите:

```bash
export OCR_NO_UPDATE=1
```

Чтобы удалить upstream-пакет:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew (macOS / Linux) {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### Скрипт установки (curl | sh) {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Скрипт оборачивает загрузку бинарного файла из upstream-релиза GitHub и проверяет контрольную сумму. Он учитывает три переменные окружения:

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | Куда положить бинарный файл. |
| `OCR_VERSION` | последний upstream-релиз | Закрепить тег upstream-релиза (например, `v1.2.3`). |
| `OCR_GITHUB_MIRROR` | *(не задана)* | Скачивать бинарный файл и контрольную сумму через домен зеркала GitHub (например, `gh-proxy.com`). |

Этот upstream-скрипт поддерживает `darwin` и `linux` на `amd64` / `arm64`. В Windows используйте upstream-установщик PowerShell:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

Он учитывает те же переменные через `$env:OCR_INSTALL_DIR`, `$env:OCR_VERSION` и `$env:OCR_GITHUB_MIRROR`. По умолчанию он устанавливает в `%LOCALAPPDATA%\Programs\ocr`.

#### Использование зеркала GitHub {#using-a-github-mirror}

Домен зеркала позволяет upstream-установщику загрузить бинарный файл релиза и контрольную сумму там, где GitHub работает медленно:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

Значение — это голое доменное имя: без схемы `https://` и без завершающего слэша. Зеркало работает как префикс пути, поэтому бинарный файл загружается с `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…`; зеркала с подменой домена не подходят. Определение версии по-прежнему обращается к API GitHub напрямую; задайте `OCR_VERSION`, чтобы пропустить его.

> **Замечание о безопасности:** зеркало — сторонний сервис. В режиме зеркала и бинарный файл, и его `sha256sum.txt` приходят из этого сервиса, поэтому вредоносное зеркало может отдать подменённый бинарный файл с соответствующей контрольной суммой. Сверяйтесь с upstream-файлом `sha256sum.txt` на [странице релизов](https://github.com/alibaba/open-code-review/releases), если зеркалу нельзя доверять.

### Бинарный файл из GitHub Release {#github-release-binary}

Upstream-проект публикует статические бинарные файлы для macOS, Linux и Windows:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

Каждый релиз также публикует `sha256sum.txt`:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

Для файлов Windows замените URL на `opencodereview-windows-amd64.exe` или `opencodereview-windows-arm64.exe`.

## Проверка установки {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version` печатает `https://github.com/alibaba/open-code-review` как запись о происхождении проекта. Это не доказывает, какой бинарный файл установлен; для этого используйте дату сборки и коммит из `ocr --version`.

Если появляется «command not found», проверьте, что каталог установки есть в `PATH`:

```bash
echo "$PATH"
```

## Включение автодополнения оболочки (необязательно) {#enable-shell-completion-optional}

`ocr` поддерживает автодополнение по Tab для bash, zsh, fish и PowerShell.

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

Инструкции для fish, PowerShell и постоянной настройки см. в [справочнике CLI](../cli-reference/#ocr-completion).

## Где OCR хранит состояние {#where-ocr-stores-state}

CLI использует `~/.opencodereview`, если `OCR_HOME` не задан или пуст. Чтобы использовать другой каталог, задайте `OCR_HOME` как абсолютный путь перед запуском OCR. В macOS или Linux:

```bash
export OCR_HOME=/data/ocr
```

Существующие данные не переносятся автоматически. Скопируйте конфигурацию и сессии перед переключением.

| Путь | Что содержит |
|---|---|
| `<storage>/config.json` | Эндпоинт LLM, язык, настройки телеметрии (управляются через `ocr config set`). |
| `<storage>/rule.json` | Необязательные глобальные правила ревью. |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | Потоковый журнал JSONL каждой сессии ревью, используемый `ocr viewer`. |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | Состояние проверки обновлений, которое пишет upstream-обёртка npm. Статический бинарный файл его не пишет. |
| `<repo>/.opencodereview/rule.json` | Необязательные правила ревью для проекта — их безопасно коммитить. |

## См. также {#see-also}

- [Быстрый старт](../quickstart/) — настройте модель и запустите первое ревью.
- [Конфигурация](../configuration/) — все переменные окружения и ключи конфигурации, которые учитывает OCR.
- [Участие в разработке](../contributing/) — сборка, тесты и отправка изменений в этот форк.
