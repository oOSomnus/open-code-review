# Open Code Review

Это личный форк [Open Code Review](https://github.com/alibaba/open-code-review), который ведёт [@oOSomnus](https://github.com/oOSomnus). Он читает Git diff, отправляет изменённый код модели и выводит комментарии ревью с путями к файлам и номерами строк. Он также умеет проверять целые файлы — с diff или без него.

Репозиторий Alibaba — это upstream-источник, из которого синхронизируется форк. Это не источник бинарного файла форка.

Переводы: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## Что понадобится {#what-you-need}

- Доступ к этому репозиторию — клон, из которого можно делать pull.
- Git 2.41 или новее.
- Go 1.26.10 или новее, чтобы собрать CLI.
- Make в Unix. В Windows команды `go` ниже работают без Make.
- API-ключ или подписка на провайдера моделей, либо существующий вход в Pi.

Node.js и npm не нужны для сборки или запуска CLI со встроенными провайдерами. Они нужны дополнительному бэкенду Pi.

## Установка {#install}

Форк не публикует пакеты npm. Соберите его из исходников:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` должен быть в `PATH`. Если первой находится другая `ocr`, приведённые ниже команды будут использовать её.

Проверьте, какая сборка запускается:

```bash
ocr --version
```

`ocr --version` выводит версию, коммит, платформу и дату сборки. `ocr version` также печатает URL upstream-репозитория; эта строка фиксирует происхождение проекта, а не то, какой бинарный файл вы установили.

### Windows {#windows}

Соберите исполняемый файл и добавьте его в `PATH`:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Подключение модели {#connect-a-model}

```bash
ocr config provider
ocr config model
```

Первая команда запрашивает провайдера и его учётные данные. Вторая выбирает модель. Обе сохраняют настройки в `~/.opencodereview/config.json`, а в конце настройки проверяют подключение.

### Использование провайдеров Pi (необязательно) {#use-pi-providers-optional}

Pi — отдельный бэкенд моделей со своим каталогом провайдеров и учётными данными для входа. OCR использует его, только если выбран провайдер Pi.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` требует Node.js 22.19 или новее и npm. `ocr pi login` сохраняет учётные данные в каталоге агента Pi (`~/.pi/agent` или каталог, указанный в `PI_CODING_AGENT_DIR`), поэтому существующий вход в Pi переиспользуется. Выберите идентификатор модели из `ocr pi models`; не вставляйте ключ в команду. Полный список команд `ocr pi` см. в [справочнике CLI](../../pages/src/content/docs/ru/cli-reference.md).

## Использование рабочего места {#use-the-workbench}

`ocr tui` открывает интерактивное рабочее место для ревью, сканирования, сессий, отчётов и настройки провайдеров:

```bash
ocr tui
```

`ocr` без аргументов открывает то же рабочее место, когда у него нет флагов, а ввод и вывод — настоящие терминалы, если только `TERM` не равен `dumb`. При перенаправленном вводе или выводе сохраняется прежнее поведение и печатается справка. Скрипты должны по-прежнему вызывать явные подкоманды, такие как `ocr review` и `ocr scan`; `ocr` без аргументов не является точкой входа для скриптов.

В рабочем месте стрелки перемещают по пунктам, Enter открывает, Ctrl+K ищет операции, а `q` завершает работу. На главном экране перечислены Review changes, Scan files, Sessions, Reports, Providers & models и другие инструменты.

Чтобы увидеть, какие файлы войдут в ревью рабочей области, не вызывая модель:

```bash
ocr review --preview
```

## Ревью кода {#review-code}

Откройте Git-репозиторий и выполните:

```bash
ocr review
```

Команда проверяет проиндексированные, непроиндексированные и неотслеживаемые изменения. Другие распространённые формы:

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

Чтобы возобновить остановленное ревью:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Upstream-дистрибуция {#upstream-distribution}

Пакет npm, формула Homebrew, установочные скрипты, переиспользуемый GitHub Action и опубликованные расширения редакторов устанавливают сборку Alibaba upstream, а не этот форк:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Они полезны, когда нужен upstream-релиз. Не используйте их, если нужен код этого форка. Сайт документации upstream — <https://open-codereview.ai>.

## Документация {#documentation}

Исходники сайта находятся в этом репозитории:

- [Установка](../../pages/src/content/docs/ru/installation.md)
- [Быстрый старт](../../pages/src/content/docs/ru/quickstart.md)
- [Конфигурация](../../pages/src/content/docs/ru/configuration.md)
- [Справочник CLI](../../pages/src/content/docs/ru/cli-reference.md)
- [Правила ревью](../../pages/src/content/docs/ru/review-rules.md)
- [Интеграции](../../pages/src/content/docs/ru/integrations/coding-agents.md)
- [FAQ](../../pages/src/content/docs/ru/faq.md)

Чтобы собрать сайт локально, см. [pages/README.md](../../pages/README.md). Развёртывание публичного сайта ограничено upstream-репозиторием; этот форк его не публикует.

## Лицензия {#license}

Apache-2.0. См. [LICENSE](../../LICENSE).
