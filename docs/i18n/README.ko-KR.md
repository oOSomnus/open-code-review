# Open Code Review

이 저장소는 [@oOSomnus](https://github.com/oOSomnus)가 관리하는 [Open Code Review](https://github.com/alibaba/open-code-review)의 개인 포크입니다. Git diff를 읽어 변경된 코드를 모델로 보내고, 파일과 줄 번호가 붙은 리뷰 코멘트를 출력합니다. diff 없이 전체 파일을 리뷰할 수도 있습니다.

Alibaba 저장소는 이 포크가 동기화하는 코드와 이력의 원천이며, 이 포크 바이너리의 배포처가 아닙니다.

번역: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## 필요한 것

- 이 저장소에 접근할 수 있는 권한과 가져올 수 있는 클론.
- Git 2.41 이상.
- CLI 빌드용 Go 1.26.10 이상.
- Unix에서는 Make. Windows에서는 아래 `go` 명령을 쓰면 Make가 필요 없습니다.
- 모델 제공자의 API key 또는 구독, 혹은 기존 Pi 로그인.

내장 제공자를 쓸 때는 CLI 빌드와 실행에 Node.js와 npm이 필요 없습니다. 선택 사항인 Pi 백엔드에만 필요합니다.

## 설치

이 포크는 npm 패키지를 배포하지 않습니다. 소스에서 빌드하세요:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin`이 `PATH`에 있어야 합니다. 앞에 다른 `ocr`이 있으면 아래 명령은 그 바이너리를 사용합니다.

어떤 빌드가 실행되는지 확인하세요:

```bash
ocr --version
```

`ocr --version`은 버전, commit, 플랫폼, 빌드 시간을 출력합니다. `ocr version`은 업스트림 저장소 URL도 출력하는데, 그 줄은 프로젝트의 출처를 기록할 뿐 설치한 바이너리를 구분하지 않습니다.

### Windows

실행 파일을 빌드해 `PATH`에 넣습니다:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## 모델 연결

```bash
ocr config provider
ocr config model
```

첫 명령은 제공자와 자격 증명을 묻고, 두 번째는 모델을 고릅니다. 둘 다 `~/.opencodereview/config.json`에 저장하며, 설정이 끝날 때 연결을 테스트합니다.

### Pi 제공자 사용(선택)

Pi는 자체 제공자 카탈로그와 로그인을 제공하는 별도의 모델 백엔드입니다. Pi 제공자를 선택할 때만 OCR이 사용합니다.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install`에는 Node.js 22.19 이상과 npm이 필요합니다. `ocr pi login`은 자격 증명을 Pi의 agent 디렉터리(`~/.pi/agent` 또는 `PI_CODING_AGENT_DIR`가 가리키는 디렉터리)에 저장하므로 기존 Pi 로그인을 재사용합니다. 모델 ID는 `ocr pi models`에서 고르고, 명령에 키를 붙여 넣지 마세요. 전체 명령 목록은 [CLI 참조](pages/src/content/docs/en/cli-reference.md)를 보세요.

## 작업대 사용

`ocr tui`는 리뷰, 스캔, 세션, 보고서, 제공자 설정을 한 화면에서 처리하는 대화형 작업대를 엽니다:

```bash
ocr tui
```

인자와 flag가 없고 입력과 출력이 모두 실제 터미널이면 맨 `ocr`도 같은 작업대를 엽니다. `TERM=dumb`은 예외입니다. 입력이나 출력이 리다이렉트되면 기존 동작을 유지해 도움말을 출력합니다. 스크립트는 계속 `ocr review`, `ocr scan` 같은 하위 명령을 명시해서 호출해야 하며, 맨 `ocr`은 스크립트 진입점이 아닙니다.

작업대에서는 방향키로 이동하고 Enter로 열며, Ctrl+K로 작업을 검색하고 `q`로 종료합니다. 홈 화면에는 Review changes, Scan files, Sessions, Reports, Providers & models 등의 항목이 있습니다.

모델을 호출하지 않고 작업 영역 리뷰에 포함될 파일만 보려면:

```bash
ocr review --preview
```

## 코드 리뷰

Git 저장소로 이동해 실행합니다:

```bash
ocr review
```

스테이지된 변경, 스테이지되지 않은 변경, 추적되지 않은 파일을 모두 리뷰합니다. 자주 쓰는 형태:

```bash
ocr review --from main                 # main 이후 이 브랜치의 변경
ocr review --commit abc123             # commit 하나
ocr scan                               # diff 없이 전체 파일
ocr scan --path src                    # 디렉터리 하나
ocr review --format json --output out.json
```

중단된 리뷰를 이어서 하려면:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## 업스트림 배포

npm 패키지, Homebrew 공식, 설치 스크립트, 재사용 GitHub Action, 배포된 편집기 확장은 모두 Alibaba 업스트림 빌드를 설치하며 이 포크가 아닙니다:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

업스트림 릴리스가 필요할 때는 사용해도 되지만, 이 포크의 코드가 필요할 때는 쓰지 마세요. 업스트림 문서 사이트는 <https://open-codereview.ai>입니다.

## 문서

사이트 소스는 이 저장소에 있습니다:

- [설치](pages/src/content/docs/en/installation.md)
- [빠른 시작](pages/src/content/docs/en/quickstart.md)
- [설정](pages/src/content/docs/en/configuration.md)
- [CLI 참조](pages/src/content/docs/en/cli-reference.md)
- [리뷰 규칙](pages/src/content/docs/en/review-rules.md)
- [통합](pages/src/content/docs/en/integrations/coding-agents.md)
- [FAQ](pages/src/content/docs/en/faq.md)

사이트를 로컬에서 빌드하려면 [pages/README.md](pages/README.md)를 보세요. 공개 사이트 배포는 업스트림 저장소로 제한되며 이 포크는 배포하지 않습니다.

## 라이선스

Apache-2.0. [LICENSE](LICENSE)를 참고하세요.
