# Open Code Review에 기여하기

이 저장소는 [alibaba/open-code-review](https://github.com/alibaba/open-code-review)의 개인 포크입니다. 개발, issue, pull request는 모두 여기 `oOSomnus/open-code-review`에서 이루어집니다. Alibaba 저장소는 이 포크가 동기화하는 업스트림 소스이며, 기여 대상이 아닙니다.

[English](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## 시작하기 전에

이 포크는 유지보수 팀이 운영하는 개방형 기여 공간이 아닙니다. 쓰기 권한은 소유자가 부여한 사람으로 제한되며, 변경 사항의 리뷰와 병합은 소유자가 수행합니다. 권한은 없지만 문제를 보고하거나 변경을 제안하고 싶다면, 이 저장소에서 issue가 활성화되어 있을 때 issue를 사용하거나 이미 공유하고 있는 채널로 소유자에게 연락하세요. 보고를 업스트림에 올리지 마세요. Alibaba 유지보수자는 이 포크의 문제를 추적하지 않습니다.

업스트림 저장소를 읽거나 클론하거나 다운로드하는 것은 괜찮습니다. 업스트림에 브랜치, issue 또는 pull request를 푸시하는 것은 이 워크플로에 포함되지 않습니다.

## 행동 강령

참여에는 서로를 존중하고 괴롭힘이 없는 환경이 필요합니다. 사람이 아니라 코드를 비판하세요. 자세한 내용은 [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md)를 참고하세요.

## 개발 환경 설정

### 사전 요구 사항

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- Unix에서는 [Make](https://www.gnu.org/software/make/); Windows에서 Make를 사용할 수 없으면 `go` 명령을 직접 사용하세요.

`pages/` 아래의 웹사이트에는 Node.js 24 LTS와 npm이 추가로 필요합니다. CLI 자체는 선택적 Pi 모델 백엔드를 사용하지 않는 한 Node.js가 필요하지 않습니다.

### 소스 가져오기

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build`는 `dist/opencodereview`(Windows에서는 `dist/opencodereview.exe`)를 생성합니다. 이 포크는 npm 패키지를 배포하지 않으므로, 체크아웃을 테스트할 때 업스트림 npm 패키지를 설치하지 마세요.

### 줄바꿈

저장소는 LF 줄바꿈을 강제합니다. 커밋 시 정규화하도록 Git을 설정하세요:

```bash
git config core.autocrlf input
```

변경으로 CRLF가 들어오면 `git add --renormalize .`를 실행하고 그 결과를 커밋하세요.

## 일상 개발

### 브랜치 생성

모든 변경은 업스트림이 아니라 이 포크의 `main`에서 시작합니다:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

작업 브랜치는 `origin`에 푸시하고, 베이스가 `oOSomnus/open-code-review:main`인 pull request를 엽니다.

접두사는 변경 종류를 나타내는 관례이며 CI 게이트가 아닙니다:

| 접두사 | 목적 |
| --- | --- |
| `feat/` | 새 기능 |
| `fix/` | 버그 수정 |
| `docs/` | 문서만 변경 |
| `refactor/` | 코드 리팩터링(동작 변경 없음) |
| `test/` | 테스트 추가 또는 갱신 |
| `chore/` | 빌드, CI 또는 도구 변경 |

### 커밋 메시지

커밋 메시지는 영어로 작성합니다. [Conventional Commits](https://www.conventionalcommits.org/) 형식을 권장합니다:

```
<type>(<scope>): <short summary>

[optional body]
```

예:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

`PR Commit Policy`는 pull request 제목과 본문을 포함한 모든 커밋 메시지를 검사합니다. `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]` 또는 `skip-checks: true` 줄을 포함하지 마세요. 실패하면 제목을 수정하거나 해당 커밋을 다시 작성해 고치세요. 나중에 깨끗한 커밋을 추가해도 이전 위반은 사라지지 않습니다. pull request 설명은 검사하지 않습니다.

### 검증

변경에 맞는 검사를 실행합니다. Go 코드의 경우:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage`는 CI에서 사용하는 전체 커버리지 90% 임계값을 강제합니다. 웹사이트의 경우 `pages/`에서:

```bash
npm install
npm run typecheck
npm test
npm run build
```

문서만 변경하면 Go CI 작업은 실행되지 않습니다. `ci.yml`이 Markdown 경로를 무시하기 때문입니다. 번역 및 링크 검사 등 트리거 경로가 일치하는 다른 워크플로는 GitHub에서 계속 실행됩니다. 리뷰를 요청하기 전에 아래에 나열된 관련 로컬 검사를 실행하세요.

### 라이선스 헤더

모든 소스 파일(`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`)에는 SPDX 헤더가 필요합니다. 파일을 만든 후 실행하세요:

```bash
make license-add
```

### 코드 스타일

- `make check`는 제자리에서 포맷하고 정리합니다. 먼저 별도의 포맷 도구를 실행하지 마세요.
- 소스 파일은 영어로 작성합니다. `make english-check`는 문서화된 예외 마커 밖의 비 ASCII 문자를 거부합니다.
- `internal/llm/providers.go`의 프로바이더 프리셋을 변경한 후에는 `go generate ./internal/llm`을 실행하고 생성된 두 파일을 모두 커밋하세요.
- 주석은 코드로 표현할 수 없는 제약에 대해서만 작성합니다. 변경 사항을 설명하거나, 업스트림 issue 번호를 인용하거나, 자리 표시자를 남기지 마세요.

### 테스트

동작 변경에는 테스트를 추가합니다. 버그 수정에는 수정 전에는 실패하고 수정 후에는 통과하는 테스트가 필요합니다. `LC_ALL=C`가 설정되도록 `go test`를 직접 실행하지 말고 `make test`를 실행하세요.

## 포크와 업스트림 동기화

이 단계는 유지보수자 작업입니다. 업스트림에서 읽고 이 포크에만 씁니다.

### 전체 동기화

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

`upstream` 원격이 없을 때만 `git remote add` 줄을 실행하세요. `upstream` 원격이 있지만 Alibaba 저장소가 아닌 곳을 가리키면 멈추고 의도적으로 수정하세요. 원격을 무작정 덮어쓰지 마세요.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

`git merge-base --is-ancestor upstream/main HEAD`가 성공하면 포크에 이미 업스트림 `main`이 포함된 것입니다. 빈 pull request를 열지 마세요. 그렇지 않으면 병합하고 충돌을 직접 해결합니다:

```bash
git merge --no-ff upstream/main
```

포크 고유의 동작과 진입점을 유지하고, 여전히 적용되는 업스트림 수정을 가져오세요. 병합을 안전하게 해결할 수 없으면 부분 결과를 푸시하지 말고 `git merge --abort`를 실행하세요. 업스트림 커밋, 충돌 판단, 검증 내용을 pull request에 기록하세요.

업스트림 병합 커밋이 포함된 pull request는 조상 관계를 그대로 유지하여 병합해야 합니다. squash하거나 rebase하면 다음 동기화에서 같은 업스트림 커밋이 다시 나타납니다. 저장소가 squash 또는 rebase 병합만 허용한다면, 조상 관계를 보존하는 방식으로 병합할 수 있도록 동기화 pull request를 소유자에게 남겨 두세요. `main`에 직접 푸시하지 마세요.

### 단일 기능 이식

별도의 토픽 브랜치를 사용하고 기능을 구현하는 커밋을 체리픽하세요:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

의존성 순서대로 커밋을 선택하고 병합 커밋의 주 부모를 추측하지 마세요. 의존성이나 변경이 이미 포함되어 있는지 확인할 수 없으면 멈추고 먼저 `git log`와 업스트림 diff로 추적하세요. 소스 커밋이 기록되도록 `-x` 줄을 유지하세요. 충돌은 위와 같이 해결하고, 안전하게 해결할 수 없으면 `git cherry-pick --abort`를 사용하세요.

푸시는 토픽 브랜치만 하며, 업스트림이나 그 태그에는 절대 푸시하지 않습니다:

```bash
git push --no-follow-tags -u origin HEAD
```

포크의 공개된 `main`을 다시 쓰지 마세요.

## 문서

### 파일과 번역

| 파일 그룹 | 목적 |
| --- | --- |
| `README.md`와 `docs/i18n/README.*.md` | 짧은 진입점과 9개 번역 |
| `CONTRIBUTING.md`와 `docs/i18n/CONTRIBUTING.*.md` | 이 가이드와 8개 번역 |
| `pages/src/content/docs/<locale>/` | 문서 사이트: 영어 및 `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi`와 `id`는 영어로 폴백 |
| `pages/src/i18n/<locale>.ts` | 번역된 레이블을 포함한 사이트 인터페이스 문자열 |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | 제공되는 동작을 설명하는 통합 가이드 |

모든 README 번역은 `README.md`와 동일한 제목 구조를 유지해야 합니다. 블로킹 `readmes` 검사가 제목 개요를 비교합니다. 코드 블록, 명령, 경로, 링크 대상은 언어 간에 동일하게 유지하고 설명 문구만 번역하세요. 사이트 문서 페이지에서는 제목 텍스트를 번역할 때도 `{#id}` 구문으로 영어 앵커 ID를 유지해야 합니다.

### 문서를 갱신해야 할 때

| 변경 | 갱신 대상 |
| --- | --- |
| 포크 워크플로, 기여 정책 또는 저장소 설정 | 이 가이드, 8개 번역, 사이트의 `contributing` 페이지 |
| 설치, 첫 실행 경로 또는 루트 README | `README.md`, 9개 번역, `pages/src/content/docs/` 아래의 관련 사이트 페이지 |
| CLI 명령, 플래그, 설정 키 또는 출력 | 이를 설명하는 사이트 주제(`cli-reference`, `configuration`, `quickstart`, `faq`, 통합 페이지)와 이를 사용하는 모든 예제 |
| 배포나 지원 링크를 건드리는 업스트림 동기화 | 각 URL을 다시 확인: Alibaba 링크는 업스트림 소스, 업스트림 릴리스, 업스트림 이력을 의미할 때만 유지하고, 이 포크의 설치 또는 지원 채널로 사용하지 않기 |

업스트림 배포 채널은 계속 사용할 수 있습니다. npm, Homebrew, 업스트림 설치 스크립트, 업스트림 재사용 Action, 게시된 편집기 확장은 이 포크가 아니라 Alibaba 빌드를 설치합니다. 이들을 업스트림 옵션으로 설명하고 이 포크의 바이너리를 얻는 방법으로 제시하지 마세요.

## Pull Request 제출

1. pull request당 하나의 논리적 변경을 유지합니다.
2. 무엇을 왜 변경했는지 설명하고 범위가 바뀌면 설명을 갱신합니다.
3. 변경을 다루는 검사를 실행합니다.
4. 관련 issue가 있으면 링크합니다.
5. AI가 작업을 도왔다면 AI 공개를 포함해 pull request 템플릿을 작성합니다.

커밋 메시지와 같은 Conventional Commits 형식의 제목을 사용하세요:

```
feat(viewer): add session search
```

이 저장소에서는 소유자가 pull request를 리뷰합니다. 리뷰 기한은 보장되지 않으며, 에스컬레이션할 별도의 유지보수 팀도 없습니다.

## AI 지원 개발

AI 또는 LLM 도구의 사용은 허용됩니다. 하지만 리뷰되지 않은 모델 출력은 허용되지 않습니다. AI가 관여했다면 다음 규칙을 따르세요:

1. 최초 issue 또는 pull request에서 AI/LLM을 사용했음을 공개하고 사용한 도구나 모델을 명시합니다.
2. 모델이 작성한 모든 줄과 그것이 변경한 내용을 이해합니다.
3. 리뷰를 요청하기 전에 AI가 생성한 코드, 텍스트 및 기타 콘텐츠를 모두 리뷰합니다.
4. `AI generated -> fixed -> fixed -> fixed` 같은 반복을 제출하지 말고 먼저 결과를 정리하세요.
5. 리뷰어의 질문에는 직접 답하세요. AI는 문구를 번역하거나 다듬는 데 사용할 수 있지만 설명은 본인의 것이어야 합니다.
6. `Assisted-by`, `Co-developed-by` 또는 유사한 트레일러를 포함해 커밋을 AI/LLM에 귀속시키지 마세요.
7. 커밋 메시지는 짧게 유지하고 중요한 맥락은 pull request 설명에 넣으세요.
8. 이 규칙을 따를 수 없으면 변경을 제출하지 마세요.

## 라이선스

기여하면 해당 기여가 [Apache License 2.0](../../LICENSE)에 따라 라이선스된다는 데 동의하는 것으로 간주됩니다.
