---
title: Быстрый старт
sidebar:
  order: 3
---

Запустите первое код-ревью за несколько минут.

## Предварительные требования {#prerequisites}

- **Git ≥ 2.41**
- **Go ≥ 1.26.10**, чтобы собрать этот форк из исходников.
- **API-ключ LLM или существующий вход в Pi**, если только вы не используете [режим делегирования](../integrations/delegate/), где модель предоставляет основной агент.

Node.js и npm не нужны для встроенных провайдеров. Они нужны только дополнительному бэкенду Pi.

## Шаг 1 — Установите CLI {#step-1-install-the-cli}

Этот форк не публикуется в npm. Соберите его из исходников:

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

> См. [Установку](../installation/): сборка для Windows, шаги обновления и upstream-каналы распространения Alibaba, которые устанавливают другую сборку.

## Шаг 2 — Настройте LLM {#step-2-configure-an-llm}

> Если вы используете [режим делегирования](../integrations/delegate/) (например, работаете внутри Claude Code), модель предоставляет основной агент — переходите сразу к шагу 4.

```bash
ocr config provider
```

Команда позволяет выбрать встроенного или пользовательского провайдера, ввести API-ключ и выбрать модель, сохраняет всё в файл конфигурации, а затем один раз запускает `ocr llm test`, чтобы проверить эндпоинт. Чтобы позже сменить модель:

```bash
ocr config model
```

### Альтернатива: неинтерактивная команда {#alternative-non-interactive-command}

В CI или среде без TUI запишите те же параметры напрямую через `ocr config set`:

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## Шаг 3 — Проверьте подключение {#step-3-test-connectivity}

```bash
ocr llm test
```

Если появляется ошибка вроде `no valid LLM endpoint configured`, перепроверьте конфигурацию из шага 2. Код 401 / 403 означает, что токен неверный или истёк.

## Шаг 4 — Запустите первое ревью {#step-4-run-your-first-review}

Перейдите в любой Git-репозиторий и выполните:

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> Полный список флагов `ocr review` (настройка параллельности, формат вывода, режим аудитории, фоновый контекст и другое), а также все остальные подкоманды см. в [справочнике CLI](../cli-reference/).

### Хотите сначала увидеть, что попадёт в ревью? {#want-to-see-what-would-be-reviewed-first}

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### Предпочитаете терминальный интерфейс? {#prefer-a-terminal-ui}

`ocr tui` открывает рабочее место с разделами Review changes, Scan files, Sessions, Reports и Providers & models на одном экране. `ocr` без аргументов и флагов открывает то же рабочее место, если ввод и вывод — терминалы; при перенаправленных потоках вместо этого печатается справка. Скрипты должны по-прежнему вызывать `ocr review` и `ocr scan` явно. Клавиши и подробности поведения см. в [справочнике CLI](../cli-reference/#ocr-tui).

### JSON-вывод для систем {#json-output-for-systems}

`--audience agent` подавляет человеко-ориентированный интерфейс прогресса, поэтому в stdout остаются только JSON и итоговая сводка — именно то, что нужно вызывающему агенту или CI-скрипту.

```bash
ocr review --format json --audience agent > review.json
```

## См. также {#see-also}

- [Установка](../installation/) — все способы установки и каталог состояния OCR.
- [Конфигурация](../configuration/) — все переменные окружения, ключи конфигурации и встроенные провайдеры.
- [Справочник CLI](../cli-reference/) — все подкоманды, флаги и режимы вывода.
- [Правила ревью](../review-rules/) — настройте, что попадает в ревью.
- [Интеграции](../integrations/coding-agents/) — настройте OCR в своём агенте для разработки или запустите его в [CI/CD](../integrations/ci/).
- [FAQ](../faq/) — известные ошибки и способы их устранения.
