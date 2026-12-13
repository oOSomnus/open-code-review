---
title: Como contribuir
sidebar:
  order: 13
---

Este site pertence ao fork pessoal em `oOSomnus/open-code-review`. O desenvolvimento, as issues e os pull requests acontecem lá. O repositório Alibaba é a origem upstream da qual o fork sincroniza, não o lugar para relatar problemas deste fork.

## Quem pode contribuir {#who-can-contribute}

O acesso de escrita é limitado às pessoas a quem o proprietário o concedeu. Se você não tem acesso, use uma issue quando este repositório tiver issues habilitadas, ou contate o proprietário por um canal que vocês já compartilham. Não abra o relato no upstream.

## Para onde vão as mudanças {#where-changes-go}

- Crie a branch a partir de `origin/main` e abra pull requests contra `oOSomnus/open-code-review:main`.
- Mantenha uma mudança lógica por pull request e descreva o que mudou e por quê.
- Siga as regras de divulgação de IA e de revisão do guia do repositório.

O fluxo de trabalho canônico, incluindo verificações de commit, cabeçalhos de licença e o procedimento de sincronização com o upstream, está em [CONTRIBUTING.md](https://github.com/oOSomnus/open-code-review/blob/main/CONTRIBUTING.md).

## Desenvolvimento e sincronização com o upstream {#development-and-upstream-sync}

O trabalho diário começa no `main` do fork. Sincronizar o upstream é uma operação separada do mantenedor: busque `alibaba/open-code-review`, faça merge ou cherry-pick de forma deliberada e registre o commit upstream no pull request. Não faça push para o upstream nem para as tags dele, e não reescreva o `main` publicado do fork.

## Verificações {#checks}

Para mudanças em Go, execute `make check`, `make test` e `make build`. Para mudanças no site, execute `npm run typecheck`, `npm test` e `npm run build` em `pages/`. Mudanças de documentação apenas em Markdown não executam o job de CI de Go, mas os fluxos de tradução e de links ainda rodam quando os caminhos correspondem.

## Traduções {#translations}

As traduções do README devem manter a mesma estrutura de títulos do `README.md`. As páginas do site mantêm os IDs de título em inglês com `{#id}` quando um título é traduzido, e `vi` e `id` recorrem ao inglês nas páginas de documentação. Atualize as traduções afetadas na mesma mudança do texto em inglês.

## Veja também {#see-also}

- [Arquitetura](../architecture/) — o modelo mental por trás do pipeline de revisão.
- [Ferramentas](../tools/) — ferramentas embutidas e como são registradas.
- [Instalação](../installation/) — compile este fork a partir do código-fonte.
