# Open Code Review

Este é o fork pessoal do [Open Code Review](https://github.com/alibaba/open-code-review) mantido por [@oOSomnus](https://github.com/oOSomnus). Ele lê um diff do Git, envia o código alterado a um modelo e imprime comentários de revisão com arquivo e linha. Também revisa arquivos inteiros, com ou sem diff.

O repositório Alibaba é a origem do código e do histórico que este fork sincroniza. Ele não é a origem do binário deste fork.

Traduções: [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md)

## O que você precisa

- Acesso a este repositório, por meio de um clone do qual você possa puxar.
- Git 2.41 ou mais recente.
- Go 1.26.10 ou mais recente, para compilar a CLI.
- Make no Unix. No Windows, os comandos `go` abaixo funcionam sem Make.
- Uma chave de API ou assinatura de um provedor de modelo, ou um login Pi existente.

Node.js e npm não são necessários para compilar ou executar a CLI com os provedores embutidos. O backend Pi opcional precisa deles.

## Instalação

O fork não publica pacotes npm. Compile a partir do código-fonte:

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` precisa estar no `PATH`. Se outro `ocr` aparecer primeiro, os comandos abaixo usarão esse binário.

Confirme qual build está em execução:

```bash
ocr --version
```

`ocr --version` imprime versão, commit, plataforma e data de compilação. `ocr version` também imprime a URL do repositório upstream; essa linha registra a origem do projeto, não identifica o binário instalado.

### Windows

Compile o executável e coloque-o no `PATH`:

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Conectar um modelo

```bash
ocr config provider
ocr config model
```

O primeiro comando pergunta o provedor e as credenciais. O segundo escolhe o modelo. Ambos gravam em `~/.opencodereview/config.json`, e a configuração testa a conexão ao terminar.

### Usar provedores Pi (opcional)

Pi é um backend de modelos separado, com catálogo de provedores e logins próprios. O OCR só o usa quando você seleciona um provedor Pi.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` precisa de Node.js 22.19 ou mais recente e npm. `ocr pi login` guarda as credenciais no diretório de agente do Pi (`~/.pi/agent`, ou o diretório indicado por `PI_CODING_AGENT_DIR`), então um login Pi existente é reutilizado. Escolha o ID do modelo em `ocr pi models`; não cole uma chave no comando. A lista completa está na [referência da CLI](pages/src/content/docs/en/cli-reference.md).

## Usar o workbench

`ocr tui` abre um workbench interativo para revisão, varredura, sessões, relatórios e configuração de provedores:

```bash
ocr tui
```

O `ocr` sem argumentos abre o mesmo workbench quando não há flags e tanto a entrada quanto a saída são terminais reais, exceto com `TERM=dumb`. Entrada ou saída redirecionada mantém o comportamento antigo e imprime a ajuda. Scripts devem continuar chamando subcomandos explícitos como `ocr review` e `ocr scan`; o `ocr` sozinho não é ponto de entrada para scripts.

No workbench, use as setas para navegar, Enter para abrir, Ctrl+K para buscar operações e `q` para sair. A tela inicial lista Review changes, Scan files, Sessions, Reports, Providers & models e outras ferramentas.

Para ver quais arquivos uma revisão do workspace incluiria sem chamar um modelo:

```bash
ocr review --preview
```

## Revisar código

Entre em qualquer repositório Git e execute:

```bash
ocr review
```

Isso revisa alterações preparadas, não preparadas e não rastreadas. Outras formas comuns:

```bash
ocr review --from main                 # esta branch desde main
ocr review --commit abc123             # um commit
ocr scan                               # arquivos inteiros, sem diff
ocr scan --path src                    # um diretório
ocr review --format json --output out.json
```

Para retomar uma revisão interrompida:

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Distribuição upstream

O pacote npm, a fórmula Homebrew, os scripts de instalação, a GitHub Action reutilizável e as extensões de editor publicadas instalam o build do Alibaba upstream, não este fork:

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Use-os quando quiser a versão upstream; não os use se precisar do código deste fork. O site de documentação upstream é <https://open-codereview.ai>.

## Documentação

As fontes do site ficam neste repositório:

- [Instalação](pages/src/content/docs/en/installation.md)
- [Início rápido](pages/src/content/docs/en/quickstart.md)
- [Configuração](pages/src/content/docs/en/configuration.md)
- [Referência da CLI](pages/src/content/docs/en/cli-reference.md)
- [Regras de revisão](pages/src/content/docs/en/review-rules.md)
- [Integrações](pages/src/content/docs/en/integrations/coding-agents.md)
- [FAQ](pages/src/content/docs/en/faq.md)

Para compilar o site localmente, veja [pages/README.md](pages/README.md). A publicação do site público é limitada ao repositório upstream; este fork não a publica.

## Licença

Apache-2.0. Veja [LICENSE](LICENSE).
