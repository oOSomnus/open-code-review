---
title: 기여하기
sidebar:
  order: 13
---

이 사이트는 `oOSomnus/open-code-review`의 개인 포크에 속합니다. 개발, 이슈, 풀 리퀘스트도 그곳에서 진행됩니다. Alibaba 저장소는 이 포크가 동기화해 오는 업스트림 소스이며, 이 포크의 문제를 보고하는 곳이 아닙니다.

## 기여할 수 있는 사람 {#who-can-contribute}

쓰기 권한은 저장소 소유자가 부여한 사람으로 제한됩니다. 권한이 없다면 이 저장소에서 이슈가 활성화된 경우 이슈를 사용하고, 그렇지 않으면 이미 공유 중인 채널로 소유자에게 연락하세요. 보고를 업스트림에 열지 마세요.

## 변경을 보내는 곳 {#where-changes-go}

- `origin/main`에서 브랜치를 만들고 `oOSomnus/open-code-review:main`을 대상으로 풀 리퀘스트를 엽니다.
- 풀 리퀘스트 하나에는 논리적 변경 하나만 담고, 무엇을 왜 바꿨는지 설명합니다.
- 저장소 안내의 AI 공개 및 리뷰 규칙을 따릅니다.

커밋 검사, 라이선스 헤더, 업스트림 동기화 절차를 포함한 정식 워크플로는 [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md)에 있습니다.

## 개발과 업스트림 동기화 {#development-and-upstream-sync}

일상 개발은 포크의 `main`에서 시작합니다. 업스트림 동기화는 별도의 메인테이너 작업입니다. `alibaba/open-code-review`를 페치하고 신중하게 머지하거나 체리픽한 뒤, 풀 리퀘스트에 업스트림 커밋을 기록하세요. 업스트림이나 그 태그로 푸시하지 말고, 포크의 게시된 `main`을 다시 쓰지 마세요.

## 검사 {#checks}

Go 변경에는 `make check`, `make test`, `make build`를 실행하세요. 사이트 변경에는 `pages/`에서 `npm run typecheck`, `npm test`, `npm run build`를 실행하세요. 문서만 바꾸는 Markdown 변경은 Go CI 작업을 실행하지 않지만, 경로가 맞으면 번역과 링크 워크플로는 여전히 실행됩니다.

## 번역 {#translations}

README 번역은 `README.md`와 같은 제목 구조를 유지해야 합니다. 사이트 페이지는 제목을 번역할 때 `{#id}`로 영어 제목 ID를 유지하고, `vi`와 `id`는 문서 페이지에서 영어로 대체됩니다. 영어 원문을 바꿀 때는 같은 변경에서 영향을 받는 번역도 함께 고치세요.

## 함께 보기 {#see-also}

- [아키텍처](../architecture/) — 리뷰 파이프라인의 사고 모델.
- [도구](../tools/) — 내장 도구와 등록 방식.
- [설치](../installation/) — 이 포크를 소스에서 빌드하기.
