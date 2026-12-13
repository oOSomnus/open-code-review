# Como contribuir com o OpenCodeReview

Este repositório é um fork pessoal de [alibaba/open-code-review](https://github.com/alibaba/open-code-review). O desenvolvimento, as issues e os pull requests acontecem aqui, em `oOSomnus/open-code-review`. O repositório da Alibaba é a origem upstream da qual este fork sincroniza; ele não é um destino de contribuição.

[English Version](../../CONTRIBUTING.md) | [简体中文版](CONTRIBUTING.zh-CN.md) | [日本語版](CONTRIBUTING.ja-JP.md) | [한국어](CONTRIBUTING.ko-KR.md) | [Русский](CONTRIBUTING.ru-RU.md) | [Türkçe](CONTRIBUTING.tr-TR.md) | [Tiếng Việt](CONTRIBUTING.vi-VN.md) | [Bahasa Indonesia](CONTRIBUTING.id-ID.md) | [Português (Brasil)](CONTRIBUTING.pt-BR.md)

## Antes de começar

O fork não é um espaço aberto para contribuições com uma equipe de mantenedores. O acesso de escrita é limitado às pessoas a quem o proprietário o concedeu, e o proprietário revisa e faz o merge das alterações. Se você não tem acesso mas quer relatar um problema ou sugerir uma alteração, use uma issue caso este repositório tenha issues habilitadas, ou entre em contato com o proprietário por um canal que vocês já compartilham. Não abra o relato no upstream: os mantenedores da Alibaba não acompanham os problemas deste fork.

Ler, clonar ou baixar do repositório upstream não tem problema. Enviar branches, issues ou pull requests para lá não faz parte deste fluxo de trabalho.

## Código de conduta

A participação exige um ambiente respeitoso e livre de assédio. Critique o código, não as pessoas. Consulte [CODE_OF_CONDUCT.md](../../CODE_OF_CONDUCT.md).

## Configuração de desenvolvimento

### Pré-requisitos

- [Go 1.26.10+](https://go.dev/dl/)
- [Git 2.41+](https://git-scm.com/)
- [Make](https://www.gnu.org/software/make/) no Unix; no Windows, use os comandos `go` diretamente quando o Make não estiver disponível.

O site em `pages/` também precisa de Node.js 24 LTS e npm. A própria CLI não precisa de Node.js, a menos que você use o backend de modelo Pi opcional.

### Obter o código-fonte

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
make test
```

`make build` grava `dist/opencodereview` (`dist/opencodereview.exe` no Windows). O fork não publica pacotes npm, então não instale o pacote npm do upstream quando precisar testar seu checkout.

### Fins de linha

O repositório impõe fins de linha LF. Configure o Git para normalizar no commit:

```bash
git config core.autocrlf input
```

Se uma alteração introduzir CRLF, execute `git add --renormalize .` e faça o commit do resultado.

## Desenvolvimento diário

### Criação de branches

Comece toda alteração a partir da `main` do fork, não do upstream:

```bash
git fetch origin
git switch -c feat/your-feature-name origin/main
```

Envie as branches de trabalho para `origin` e abra pull requests cuja base seja `oOSomnus/open-code-review:main`.

Os prefixos descrevem o tipo de alteração e são uma convenção, não um portão de CI:

| Prefixo     | Finalidade                                |
| ----------- | ----------------------------------------- |
| `feat/`     | Nova funcionalidade                       |
| `fix/`      | Correção de bug                           |
| `docs/`     | Apenas documentação                       |
| `refactor/` | Refatoração de código (sem mudança de comportamento) |
| `test/`     | Adição ou atualização de testes           |
| `chore/`    | Alterações de build, CI ou ferramentas    |

### Mensagens de commit

Escreva as mensagens de commit em inglês. O formato [Conventional Commits](https://www.conventionalcommits.org/) é recomendado:

```
<type>(<scope>): <short summary>

[optional body]
```

Exemplos:

```
feat(viewer): add session search
fix(llm): handle timeout errors in Anthropic API calls
docs(README): update configuration examples
```

O `PR Commit Policy` verifica o título do pull request e todas as mensagens de commit, incluindo o corpo. Não inclua `[skip ci]`, `[ci skip]`, `[no ci]`, `[skip actions]`, `[actions skip]` nem uma linha `skip-checks: true`. Corrija uma falha editando o título ou reescrevendo os commits afetados; um commit limpo posterior não remove uma violação anterior. As descrições de pull request não são verificadas.

### Verificação

Execute as verificações que correspondem à alteração. Para código Go:

```bash
make check   # license headers, English-only sources, go mod tidy, gofmt, go vet
make test    # unit tests with the race detector
make build
```

`make coverage` impõe o limite de cobertura total de 90% usado pela CI. Para o site, a partir de `pages/`:

```bash
npm install
npm run typecheck
npm test
npm run build
```

Alterações apenas de documentação não executam o job de CI do Go, porque `ci.yml` ignora caminhos Markdown. O GitHub ainda executa outros workflows quando os caminhos de gatilho correspondem, incluindo verificações de tradução e de links. Execute as verificações locais relevantes listadas abaixo antes de solicitar revisão.

### Cabeçalhos de licença

Todo arquivo-fonte (`.go`, `.js`, `.mjs`, `.ts`, `.tsx`, `.kt`, `.kts`, `.sh`, `.py`, `.css`) precisa de um cabeçalho SPDX. Depois de criar arquivos, execute:

```bash
make license-add
```

### Estilo de código

- `make check` formata e organiza no próprio local; não execute ferramentas de formatação separadas antes.
- Os arquivos-fonte são escritos em inglês. `make english-check` rejeita letras não ASCII fora dos marcadores de isenção documentados.
- Execute `go generate ./internal/llm` após alterar os presets de provedores em `internal/llm/providers.go`, e faça o commit dos dois arquivos gerados.
- Comente apenas restrições que o código não consegue expressar. Não narre a alteração, não cite números de issues upstream e não deixe placeholders.

### Testes

Adicione testes para mudanças de comportamento. Uma correção de bug precisa de um teste que falhe antes da correção e passe depois dela. Execute `make test` em vez de `go test` diretamente para que `LC_ALL=C` seja definido.

## Mantendo o fork sincronizado com o upstream

Estas etapas são operações de mantenedor. Elas leem do upstream e escrevem apenas neste fork.

### Sincronização completa

```bash
git status                     # start from a clean work tree
git remote -v                  # origin must be oOSomnus/open-code-review
git remote add upstream https://github.com/alibaba/open-code-review.git
```

Execute a linha `git remote add` apenas quando não existir um remote `upstream`. Se existir um remote `upstream` mas ele apontar para outro lugar que não o repositório da Alibaba, pare e corrija-o deliberadamente; não sobrescreva remotes às cegas.

```bash
git fetch origin
git fetch --no-tags upstream
git switch -c chore/sync-upstream-YYYY-MM-DD origin/main
git rev-parse upstream/main
git log --oneline origin/main..upstream/main
```

Se `git merge-base --is-ancestor upstream/main HEAD` for bem-sucedido, o fork já contém a `main` do upstream; não abra um pull request vazio. Caso contrário, faça o merge e resolva os conflitos manualmente:

```bash
git merge --no-ff upstream/main
```

Mantenha o comportamento e os pontos de entrada específicos do fork, e aplique as correções do upstream que ainda se aplicam. Se o merge não puder ser resolvido com segurança, execute `git merge --abort` em vez de enviar um resultado parcial. Registre o commit upstream, as decisões sobre conflitos e a verificação no pull request.

Um pull request que contém commits de merge do upstream deve ser mesclado com sua ancestralidade intacta. Não o faça squash nem rebase, ou a próxima sincronização apresentará os mesmos commits upstream novamente. Se o repositório permitir apenas merges squash ou rebase, deixe o pull request de sincronização para o proprietário mesclar de uma forma que preserve a ancestralidade; não envie diretamente para a `main`.

### Portando uma funcionalidade

Use uma branch de tópico separada e faça cherry-pick dos commits que implementam a funcionalidade:

```bash
git switch -c feat/upstream-port origin/main
git cherry-pick -x <upstream-commit>
```

Escolha commits na ordem de dependência e não adivinhe o pai principal de um commit de merge. Se você não conseguir identificar as dependências ou se uma alteração já está presente, pare e rastreie-a por `git log` e pelo diff do upstream primeiro. Mantenha a linha `-x` para que o commit de origem seja registrado. Resolva os conflitos como acima, usando `git cherry-pick --abort` quando um conflito não puder ser resolvido com segurança.

Envie apenas a branch de tópico, e nunca o upstream ou suas tags:

```bash
git push --no-follow-tags -u origin HEAD
```

Não reescreva a `main` publicada do fork.

## Documentação

### Arquivos e traduções

| Grupo de arquivos | Finalidade |
| --- | --- |
| `README.md` e `docs/i18n/README.*.md` | Ponto de entrada curto e suas nove traduções |
| `CONTRIBUTING.md` e `docs/i18n/CONTRIBUTING.*.md` | Este guia e suas oito traduções |
| `pages/src/content/docs/<locale>/` | O site de documentação: inglês mais `zh`, `ja`, `ko`, `ru`, `tr`, `pt`; `vi` e `id` usam o inglês como fallback |
| `pages/src/i18n/<locale>.ts` | Strings da interface do site, incluindo rótulos traduzidos |
| `examples/`, `extensions/`, `plugins/`, `skills/`, `acp/` | Guias de integração que descrevem o comportamento entregue |

Todas as traduções do README devem manter a mesma estrutura de títulos do `README.md`; a verificação bloqueante `readmes` compara o esboço de títulos. Mantenha blocos de código, comandos, caminhos e destinos de links idênticos entre os idiomas; traduza apenas a prosa. As páginas de documentação do site devem manter IDs de âncora em inglês com a sintaxe `{#id}` quando o texto do título for traduzido.

### Quando atualizar a documentação

| Alteração | Atualizar |
| --- | --- |
| Fluxo de trabalho do fork, política de contribuição ou configuração do repositório | Este guia, suas oito traduções e a página `contributing` do site |
| Instalação, caminho de primeira execução ou README raiz | `README.md`, suas nove traduções e as páginas do site afetadas em `pages/src/content/docs/` |
| Comando da CLI, flag, chave de configuração ou saída | Os tópicos do site que o documentam (`cli-reference`, `configuration`, `quickstart`, `faq` e páginas de integração) e qualquer exemplo que o use |
| Sincronização do upstream que toca links de distribuição ou suporte | Verifique cada URL: mantenha o link da Alibaba apenas onde ele significa origem upstream, releases upstream ou histórico upstream, e nunca como canal de instalação ou suporte deste fork |

Os canais de distribuição do upstream continuam disponíveis. npm, Homebrew, os scripts de instalação do upstream, a Action reutilizável do upstream e as extensões de editor publicadas instalam o build da Alibaba, não este fork. Descreva-os como opções do upstream e não os apresente como forma de obter o binário do fork.

## Enviando um pull request

1. Mantenha uma alteração lógica por pull request.
2. Explique o que mudou e por quê, e atualize a descrição se o escopo mudar.
3. Execute as verificações que cobrem a alteração.
4. Vincule issues relacionadas quando existirem.
5. Preencha o template de pull request, incluindo a divulgação de IA quando a IA ajudou no trabalho.

Use um título no mesmo formato Conventional Commits das mensagens de commit:

```
feat(viewer): add session search
```

O proprietário revisa os pull requests neste repositório. Não há prazo de revisão garantido, nem uma equipe separada de mantenedores para escalar.

## Desenvolvimento assistido por IA

O uso de ferramentas de IA ou LLM é permitido. Saída de modelo não revisada não é. Se a IA participou, siga estas regras:

1. Divulgue na issue ou no pull request inicial que você usou IA/LLM, nomeando as ferramentas ou modelos utilizados.
2. Entenda cada linha que o modelo escreveu e o que ela alterou.
3. Revise todo código, texto e outro conteúdo gerado por IA antes de pedir revisão.
4. Não envie ciclos repetidos de `AI generated -> fixed -> fixed -> fixed`; limpe o resultado primeiro.
5. Responda você mesmo às perguntas do revisor. A IA pode traduzir ou polir o texto, mas a explicação deve ser sua.
6. Não atribua commits à IA/LLM, inclusive por meio de `Assisted-by`, `Co-developed-by` ou trailers semelhantes.
7. Mantenha as mensagens de commit curtas; coloque o contexto importante na descrição do pull request.
8. Se você não conseguir seguir estas regras, não envie a alteração.

## Licença

Ao contribuir, você concorda que suas contribuições são licenciadas sob a [Apache License 2.0](../../LICENSE).
