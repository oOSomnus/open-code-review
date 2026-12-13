---
title: 빠른 시작
sidebar:
  order: 3
---

몇 분이면 첫 코드 리뷰를 실행할 수 있습니다.

## 사전 요구 사항 {#prerequisites}

- **Git ≥ 2.41**
- **Go ≥ 1.26.10** — 이 포크를 소스에서 빌드할 때 필요합니다.
- **LLM API 키 또는 기존 Pi 로그인** — [Delegation Mode](../integrations/delegate/)를 쓰면 호스트 Agent가 모델을 제공하므로 필요 없습니다.

내장 프로바이더에는 Node.js와 npm이 필요하지 않습니다. 선택 사항인 Pi 백엔드에만 필요합니다.

## 1단계 — CLI 설치 {#step-1-install-the-cli}

이 포크는 npm에 게시되지 않습니다. 소스에서 빌드하세요:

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

> Windows 빌드, 업데이트 절차, 다른 빌드를 설치하는 업스트림 Alibaba 배포 채널은 [설치](../installation/)를 참고하세요.

## 2단계 — LLM 설정 {#step-2-configure-an-llm}

> [Delegation Mode](../integrations/delegate/)(예: Claude Code 안에서 실행)를 쓰는 중이라면 호스트 Agent가 모델을 제공하므로 4단계로 건너뛰세요.

```bash
ocr config provider
```

내장 또는 커스텀 프로바이더를 고르고 API 키를 입력한 뒤 모델을 선택하면, 모든 값을 설정 파일에 저장하고 `ocr llm test`를 한 번 실행해 엔드포인트를 검증합니다. 나중에 모델을 바꾸려면:

```bash
ocr config model
```

### 대안: 비대화형 명령 {#alternative-non-interactive-command}

CI나 TUI가 없는 환경에서는 `ocr config set`으로 같은 설정 파일에 직접 기록합니다:

```bash
ocr config set provider                    anthropic
ocr config set model                       claude-opus-5-5
ocr config set providers.anthropic.api_key sk-ant-xxxxxxxxxx
```

## 3단계 — 연결 테스트 {#step-3-test-connectivity}

```bash
ocr llm test
```

`no valid LLM endpoint configured` 같은 오류가 나오면 2단계 설정을 다시 확인하세요. 401 / 403은 토큰이 잘못됐거나 만료됐다는 뜻입니다.

## 4단계 — 첫 리뷰 실행 {#step-4-run-your-first-review}

아무 Git 저장소로 이동해 실행합니다:

```bash
cd path/to/your-repo

# Workspace mode — reviews staged + unstaged + untracked changes (default)
ocr review

# Branch range — reviews feature-branch's changes since it diverged from main (merge-base mode)
ocr review --from main --to feature-branch

# Single commit — reviews the diff that commit introduced
ocr review --commit abc123
```

> `ocr review`의 전체 플래그 목록(동시성 조정, 출력 형식, 출력 대상 모드, 배경 맥락 등)과 다른 모든 하위 명령은 [CLI 레퍼런스](../cli-reference/)를 참고하세요.

### 무엇이 리뷰될지 먼저 보고 싶다면 {#want-to-see-what-would-be-reviewed-first}

```bash
ocr review --preview              # workspace
ocr review -c abc123 --preview    # commit
```

### 터미널 UI를 선호하시나요? {#prefer-a-terminal-ui}

`ocr tui`는 Review changes, Scan files, Sessions, Reports, Providers & models 항목을 한 화면에 모은 워크벤치를 엽니다. 인자와 플래그 없이 `ocr`를 실행했고 입력과 출력이 모두 터미널이면 같은 워크벤치가 열립니다. 리다이렉트된 스트림에서는 대신 도움말을 출력합니다. 스크립트는 계속 `ocr review`와 `ocr scan`을 명시적으로 호출해야 합니다. 키와 동작은 [CLI 레퍼런스](../cli-reference/#ocr-tui)를 참고하세요.

### 시스템 연동을 위한 JSON 출력 {#json-output-for-systems}

`--audience agent`는 사람용 진행 UI를 숨겨 stdout에 JSON / 최종 요약만 남깁니다. 상위 Agent나 CI 스크립트가 원하는 형태 그대로입니다.

```bash
ocr review --format json --audience agent > review.json
```

## 관련 문서 {#see-also}

- [설치](../installation/) — 모든 설치 방법과 OCR의 상태 디렉터리.
- [설정](../configuration/) — OCR이 인식하는 모든 환경 변수, 설정 키, 내장 프로바이더.
- [CLI 레퍼런스](../cli-reference/) — 모든 하위 명령, 플래그, 출력 모드.
- [리뷰 규칙](../review-rules/) — 리뷰 대상 커스터마이즈.
- [연동](../integrations/coding-agents/) — 코딩 에이전트나 [CI](../integrations/ci/)에서 OCR 사용하기.
- [FAQ](../faq/) — 알려진 오류와 해결 방법.
