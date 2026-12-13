---
title: 설치
sidebar:
  order: 4
---

이 포크는 소스에서 빌드합니다. npm 패키지, Homebrew 포뮬러, 설치 스크립트, GitHub 릴리스, 배포된 에디터 확장은 모두 업스트림 Alibaba 프로젝트의 것이며 이 포크의 코드를 담고 있지 않습니다. 아래 [업스트림 배포](#upstream-distribution-alibaba) 섹션은 그 빌드를 원하는 독자를 위해 해당 채널을 설명합니다.

## 소스에서 빌드(fork) {#build-from-source-fork}

### 사전 요구 사항 {#prerequisites}

- `oOSomnus/open-code-review`에 접근할 수 있는 클론(풀할 수 있어야 함).
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix에서는 [Make](https://www.gnu.org/software/make/). Windows에서는 `go`로 직접 빌드합니다.

CLI를 빌드하는 데 Node.js와 npm은 필요하지 않습니다. 선택 사항인 Pi 모델 백엔드나 문서 사이트에만 필요합니다.

### 빌드 {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

`make build`는 `dist/opencodereview`(Windows에서는 `dist/opencodereview.exe`)를 생성합니다.

### 설치 {#install}

빌드한 바이너리를 `ocr`이라는 이름으로 `PATH`에 두세요:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin`이 아직 `PATH`에 없다면 셸 프로필에 추가하세요. Windows에서는:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

그다음 `ocr.exe`를 `PATH`에 있는 디렉터리로 옮기세요.

### 업데이트 {#update}

포크의 `main`으로 돌아가 갱신하고, 다시 빌드한 뒤 바이너리를 교체합니다:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`git pull --ff-only`가 실패하면 로컬 `main`이 갈라진 상태입니다. 다시 빌드하기 전에 상태를 살펴보고 브랜치를 정리하세요. 검토하지 않은 작업을 리셋하지 마세요.

### 다른 플랫폼용 빌드 {#build-for-another-platform}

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

`make dist`는 `clean → build-all → sha256sum`을 실행하고 바이너리 옆에 `VERSION` 파일을 기록합니다.

### 테스트 실행 {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## 업스트림 배포(Alibaba) {#upstream-distribution-alibaba}

이 섹션의 어떤 방법도 이 포크를 설치하지 않습니다. 아래 채널은 Alibaba 업스트림 프로젝트를 내려받거나 빌드하므로 이 저장소가 아니라 업스트림의 버전, 기본값, 업데이트 동작, 서명이 적용됩니다.

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

래퍼는 백그라운드에서 npm 레지스트리를 확인하고 기본적으로 스스로 업데이트하며, 확인 사이에는 18분의 쿨다운이 있습니다. `OCR_UPDATE_INTERVAL`(분 단위)로 조정하거나 다음으로 끌 수 있습니다:

```bash
export OCR_NO_UPDATE=1
```

업스트림 패키지를 제거하려면:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew (macOS / Linux) {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### 설치 스크립트 (curl | sh) {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

이 스크립트는 업스트림 GitHub 릴리스 바이너리 다운로드를 체크섬 검증과 함께 감싼 것입니다. 세 가지 환경 변수를 인식합니다:

| 변수 | 기본값 | 용도 |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | 바이너리를 둘 위치. |
| `OCR_VERSION` | 최신 업스트림 릴리스 | 업스트림 릴리스 태그로 고정(예: `v1.2.3`). |
| `OCR_GITHUB_MIRROR` | *(설정 안 함)* | GitHub 미러 도메인을 통해 바이너리와 체크섬을 내려받습니다(예: `gh-proxy.com`). |

이 업스트림 스크립트는 `amd64` / `arm64`의 `darwin`과 `linux`를 지원합니다. Windows에서는 업스트림 PowerShell 인스톨러를 사용하세요:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

같은 변수를 `$env:OCR_INSTALL_DIR`, `$env:OCR_VERSION`, `$env:OCR_GITHUB_MIRROR`로 인식합니다. 기본 설치 위치는 `%LOCALAPPDATA%\Programs\ocr`입니다.

#### GitHub 미러 사용 {#using-a-github-mirror}

미러 도메인을 쓰면 GitHub가 느린 환경에서 업스트림 인스톨러가 릴리스 바이너리와 체크섬을 미러에서 받을 수 있습니다:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

값은 `https://` 스킴과 끝 슬래시가 없는 순수 도메인 이름입니다. 경로 접두사 미러이므로 바이너리는 `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…`에서 받습니다. 도메인 치환 방식 미러는 맞지 않습니다. 버전 확인은 여전히 GitHub API를 직접 호출하므로, 건너뛰려면 `OCR_VERSION`을 고정하세요.

> **보안 참고:** 미러는 서드파티 서비스입니다. 미러 모드에서는 바이너리와 `sha256sum.txt`가 모두 그 서비스에서 오므로, 악의적인 미러가 변조된 바이너리와 그에 맞는 체크섬을 함께 내려줄 수 있습니다. 미러를 신뢰할 수 없다면 [릴리스 페이지](https://github.com/alibaba/open-code-review/releases)의 업스트림 `sha256sum.txt`로 검증하세요.

### GitHub Release 바이너리 {#github-release-binary}

업스트림 프로젝트는 macOS, Linux, Windows용 정적 바이너리를 게시합니다:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

각 릴리스에는 `sha256sum.txt`도 함께 게시됩니다:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

Windows 자산은 URL을 `opencodereview-windows-amd64.exe` 또는 `opencodereview-windows-arm64.exe`로 바꾸세요.

## 설치 확인 {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

`ocr version`은 프로젝트의 출처를 기록하는 의미로 `https://github.com/alibaba/open-code-review`를 출력합니다. 어떤 바이너리를 설치했는지는 증명하지 않습니다. 설치 출처는 `ocr --version`의 빌드 날짜와 커밋으로 확인하세요.

"command not found"가 나오면 설치 디렉터리가 `PATH`에 있는지 확인하세요:

```bash
echo "$PATH"
```

## 셸 자동 완성 활성화(선택) {#enable-shell-completion-optional}

`ocr`은 bash, zsh, fish, PowerShell의 탭 자동 완성을 지원합니다.

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

fish, PowerShell 및 영구 설정 방법은 [CLI 레퍼런스](../cli-reference/#ocr-completion)를 참고하세요.

## OCR이 상태를 저장하는 위치 {#where-ocr-stores-state}

`OCR_HOME`이 설정되지 않았거나 비어 있으면 CLI는 `~/.opencodereview`를 사용합니다. 다른 디렉터리를 쓰려면 OCR 실행 전에 `OCR_HOME`에 절대 경로를 지정하세요. macOS나 Linux에서는:

```bash
export OCR_HOME=/data/ocr
```

기존 데이터는 자동으로 마이그레이션되지 않습니다. 전환하기 전에 설정과 세션을 복사하세요.

| 경로 | 내용 |
|---|---|
| `<storage>/config.json` | LLM 엔드포인트, 언어, 텔레메트리 설정(`ocr config set`으로 관리). |
| `<storage>/rule.json` | 선택적인 전역 리뷰 규칙. |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | 모든 리뷰 세션의 스트리밍 JSONL 기록. `ocr viewer`가 사용. |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | 업스트림 npm 래퍼가 기록하는 업데이트 확인 상태. 정적 바이너리는 기록하지 않습니다. |
| `<repo>/.opencodereview/rule.json` | 선택적인 프로젝트별 리뷰 규칙 — 커밋해도 안전. |

## 관련 문서 {#see-also}

- [빠른 시작](../quickstart/) — 모델을 설정하고 첫 리뷰를 실행합니다.
- [설정](../configuration/) — OCR이 인식하는 모든 환경 변수와 설정 키.
- [기여하기](../contributing/) — 소스 빌드, 테스트 실행, 이 포크에 변경 보내기.
