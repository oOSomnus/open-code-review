---
title: Instalação
sidebar:
  order: 4
---

Este fork é compilado a partir do código-fonte. O pacote npm, a fórmula Homebrew, os scripts de instalação, os releases do GitHub e as extensões de editor publicadas pertencem ao projeto upstream Alibaba; eles não contêm o código deste fork. A seção [Distribuição upstream](#upstream-distribution-alibaba) abaixo cobre esses canais para quem preferir essa build.

## Compilar a partir do código-fonte (fork) {#build-from-source-fork}

### Pré-requisitos {#prerequisites}

- Acesso a `oOSomnus/open-code-review`, por meio de um clone do qual você possa fazer pull.
- [Go ≥ 1.26.10](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) no Unix. No Windows, compile com `go` diretamente.

Node.js e npm não são necessários para compilar a CLI. Eles só são necessários para o backend opcional de modelos Pi ou para o site de documentação.

### Compilar {#build}

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
```

O `make build` grava `dist/opencodereview` (`dist/opencodereview.exe` no Windows).

### Instalar {#install}

Coloque o binário compilado no seu `PATH` como `ocr`:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

Se `~/.local/bin` ainda não estiver no `PATH`, adicione-o ao perfil do seu shell. No Windows:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

Depois mova `ocr.exe` para um diretório que esteja no `PATH`.

### Atualizar {#update}

Volte ao `main` do fork, atualize-o, recompile e substitua o binário:

```bash
git switch main
git fetch origin
git pull --ff-only
make build
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

Se `git pull --ff-only` falhar, o `main` local divergiu. Inspecione-o e resolva o estado da branch antes de recompilar; não faça reset de trabalho que você não revisou.

### Compilar para outra plataforma {#build-for-another-platform}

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

O `make dist` executa `clean → build-all → sha256sum` e grava um arquivo `VERSION` junto com os binários.

### Executar os testes {#run-tests}

```bash
make test               # LC_ALL=C go test -v -race -count=1
```

## Distribuição upstream (Alibaba) {#upstream-distribution-alibaba}

Nada nesta seção instala este fork. Esses canais baixam ou compilam o projeto upstream Alibaba, então a versão, os padrões, o comportamento de atualização e a assinatura deles é que valem, não os deste repositório.

### NPM {#npm}

```bash
npm install -g @alibaba-group/open-code-review
```

O wrapper consulta o registro npm em segundo plano e se atualiza por padrão, com um intervalo de 18 minutos entre as verificações. Ajuste com `OCR_UPDATE_INTERVAL` (em minutos) ou desative com:

```bash
export OCR_NO_UPDATE=1
```

Para remover o pacote upstream:

```bash
npm uninstall -g @alibaba-group/open-code-review
```

### Homebrew (macOS / Linux) {#homebrew-macos-linux}

```bash
brew install open-code-review
brew upgrade open-code-review
```

### Script de instalação (curl | sh) {#install-script-curl-sh}

```bash
curl -fsSL https://open-codereview.ai/install.sh | sh
```

O script encapsula o download do binário do release upstream do GitHub com verificação de checksum. Ele respeita três variáveis de ambiente:

| Variável | Padrão | Finalidade |
|---|---|---|
| `OCR_INSTALL_DIR` | `/usr/local/bin` | Onde colocar o binário. |
| `OCR_VERSION` | release upstream mais recente | Fixa uma tag de release upstream (por exemplo, `v1.2.3`). |
| `OCR_GITHUB_MIRROR` | *(não definida)* | Baixa o binário e o checksum por um domínio espelho do GitHub (por exemplo, `gh-proxy.com`). |

Este script upstream suporta `darwin` e `linux` em `amd64` / `arm64`. No Windows, use o instalador PowerShell upstream:

```powershell
irm https://open-codereview.ai/install.ps1 | iex
```

Ele respeita as mesmas variáveis via `$env:OCR_INSTALL_DIR`, `$env:OCR_VERSION` e `$env:OCR_GITHUB_MIRROR`. O local padrão é `%LOCALAPPDATA%\Programs\ocr`.

#### Usando um espelho do GitHub {#using-a-github-mirror}

Um domínio espelho permite que o instalador upstream baixe o binário do release e o checksum onde o GitHub está lento:

```bash
export OCR_GITHUB_MIRROR='YOUR_MIRROR_DOMAIN'
```

O valor é um nome de domínio puro: sem esquema `https://` e sem barra no final. É um espelho de prefixo de caminho, então o binário vem de `https://<mirror>/github.com/alibaba/open-code-review/releases/download/<version>/…`; espelhos que substituem o domínio não correspondem. A resolução da versão ainda chama a API do GitHub diretamente; fixe `OCR_VERSION` para evitá-la.

> **Nota de segurança:** o espelho é um serviço de terceiros. No modo espelho, tanto o binário quanto o `sha256sum.txt` vêm desse serviço, então um espelho malicioso pode servir um binário adulterado com um checksum correspondente. Confira o `sha256sum.txt` upstream na [página de releases](https://github.com/alibaba/open-code-review/releases) quando não puder confiar no espelho.

### Binário do GitHub Release {#github-release-binary}

O projeto upstream publica binários estáticos para macOS, Linux e Windows:

```bash
# macOS (Apple Silicon)
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-darwin-arm64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr

# Linux x86_64
curl -Lo ocr https://github.com/alibaba/open-code-review/releases/latest/download/opencodereview-linux-amd64
chmod +x ocr && sudo mv ocr /usr/local/bin/ocr
```

Cada release também publica um `sha256sum.txt`:

```bash
curl -LO https://github.com/alibaba/open-code-review/releases/latest/download/sha256sum.txt
shasum -a 256 -c sha256sum.txt --ignore-missing
```

Para os artefatos do Windows, substitua a URL por `opencodereview-windows-amd64.exe` ou `opencodereview-windows-arm64.exe`.

## Verificar a instalação {#verifying-the-install}

```bash
ocr --version                         # version, commit, platform, build date
ocr version                           # also prints the upstream repository URL
which ocr                             # the binary your shell resolves
```

O `ocr version` imprime `https://github.com/alibaba/open-code-review` como registro da origem do projeto. Isso não prova qual binário você instalou; use a data do build e o commit de `ocr --version` para isso.

Se aparecer "command not found", verifique se o diretório de instalação está no `PATH`:

```bash
echo "$PATH"
```

## Ativar o autocompletar do shell (opcional) {#enable-shell-completion-optional}

O `ocr` suporta autocompletar com tab no bash, zsh, fish e PowerShell.

```bash
# bash
source <(ocr completion bash)

# zsh
ocr completion zsh > "${fpath[1]}/_ocr"
```

Veja a [Referência da CLI](../cli-reference/#ocr-completion) para fish, PowerShell e instruções de configuração permanente.

## Onde o OCR guarda o estado {#where-ocr-stores-state}

A CLI usa `~/.opencodereview` quando `OCR_HOME` não está definida ou está vazia. Para usar outro diretório, defina `OCR_HOME` com um caminho absoluto antes de executar o OCR. No macOS ou no Linux:

```bash
export OCR_HOME=/data/ocr
```

Os dados existentes não são migrados automaticamente. Copie a sua configuração e as sessões antes de trocar.

| Caminho | O que guarda |
|---|---|
| `<storage>/config.json` | Endpoint do LLM, idioma e configuração de telemetria (gerenciados por `ocr config set`). |
| `<storage>/rule.json` | Regras de revisão globais opcionais. |
| `<storage>/sessions/<encoded-repo-path>/<session-id>.jsonl` | Transcrição em JSONL, gravada em streaming, de cada sessão de revisão, usada pelo `ocr viewer`. |
| `~/.opencodereview/{last-update-check,update.lock,update-available}` | Estado da verificação de atualizações gravado pelo wrapper npm upstream. O binário estático não o grava. |
| `<repo>/.opencodereview/rule.json` | Regras de revisão opcionais por projeto; pode fazer commit com segurança. |

## Veja também {#see-also}

- [Início rápido](../quickstart/): configure um modelo e faça sua primeira revisão.
- [Configuração](../configuration/): todas as variáveis de ambiente e chaves de configuração que o OCR respeita.
- [Como contribuir](../contributing/): compile, teste e envie mudanças para este fork.
