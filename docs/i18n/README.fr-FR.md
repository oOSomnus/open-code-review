# Open Code Review

Il s'agit du fork personnel de [Open Code Review](https://github.com/alibaba/open-code-review), maintenu par [@oOSomnus](https://github.com/oOSomnus). Il lit un diff Git, envoie le code modifié à un modèle et affiche des commentaires de revue avec le fichier et le numéro de ligne. Il peut aussi réviser des fichiers entiers, avec ou sans diff.

Le dépôt Alibaba est la source amont depuis laquelle ce fork se synchronise. Ce n'est pas la source du binaire de ce fork.

Traductions : [English](../../README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja-JP.md) | [한국어](README.ko-KR.md) | [Русский](README.ru-RU.md) | [Türkçe](README.tr-TR.md) | [Français](README.fr-FR.md) | [Tiếng Việt](README.vi-VN.md) | [Bahasa Indonesia](README.id-ID.md) | [Português (Brasil)](README.pt-BR.md)

## Ce dont vous avez besoin {#what-you-need}

- Un accès à ce dépôt, via un clone depuis lequel vous pouvez récupérer les mises à jour.
- Git 2.41 ou une version plus récente.
- Go 1.26.10 ou une version plus récente, pour compiler la CLI.
- Make sous Unix. Sous Windows, les commandes `go` ci-dessous fonctionnent sans Make.
- Une clé API ou un abonnement pour un fournisseur de modèle, ou une connexion Pi existante.

Node.js et npm ne sont pas nécessaires pour compiler ou exécuter la CLI avec les fournisseurs intégrés. Le backend Pi facultatif en a besoin.

## Installer {#install}

Le fork ne publie pas de packages npm. Compilez-le depuis les sources :

```bash
git clone https://github.com/oOSomnus/open-code-review.git
cd open-code-review
make build
mkdir -p "$HOME/.local/bin"
install -m 0755 dist/opencodereview "$HOME/.local/bin/ocr"
```

`~/.local/bin` doit figurer dans votre `PATH`. Si un autre `ocr` apparaît en premier, les commandes ci-dessous l'utiliseront.

Vérifiez quelle version vous exécutez :

```bash
ocr --version
```

`ocr --version` affiche la version, le commit, la plateforme et la date de compilation. `ocr version` affiche aussi l'URL du dépôt amont ; cette ligne indique l'origine du projet, et non le binaire que vous avez installé.

### Windows

Compilez l'exécutable et placez-le dans le `PATH` :

```powershell
go build -o ocr.exe ./cmd/opencodereview
```

## Connecter un modèle {#connect-a-model}

```bash
ocr config provider
ocr config model
```

La première commande demande un fournisseur et ses identifiants. La seconde choisit un modèle. Les deux enregistrent dans `~/.opencodereview/config.json`, et, à la fin, la configuration teste la connexion.

### Utiliser les fournisseurs Pi (facultatif) {#use-pi-providers-optional}

Pi est un backend de modèles distinct qui apporte son propre catalogue de fournisseurs et ses propres modes de connexion. OCR ne l'utilise que lorsque vous sélectionnez un fournisseur Pi.

```bash
ocr pi install
ocr pi providers
ocr pi login openai-codex
ocr pi models openai-codex
ocr config set provider pi:openai-codex
ocr config set model <model-id>
```

`ocr pi install` nécessite Node.js 22.19 ou une version plus récente et npm. `ocr pi login` stocke les identifiants dans le répertoire d'agent de Pi (`~/.pi/agent`, ou le répertoire indiqué par `PI_CODING_AGENT_DIR`), ainsi, une connexion Pi existante est réutilisée. Choisissez l'ID du modèle dans `ocr pi models` ; ne collez pas de clé dans une commande. Consultez la [référence CLI](../../pages/src/content/docs/en/cli-reference.md) pour la liste complète des commandes `ocr pi`.

## Utiliser l'espace de travail {#use-the-workbench}

`ocr tui` ouvre un espace de travail interactif pour la revue, le scan, les sessions, les rapports et la configuration des fournisseurs :

```bash
ocr tui
```

La commande `ocr` seule ouvre le même espace de travail lorsqu'elle n'a aucun argument, aucune option et que l'entrée comme la sortie sont de vrais terminaux, sauf si `TERM` vaut `dumb`. Une entrée ou une sortie redirigée conserve l'ancien comportement et affiche l'aide à la place. Les scripts doivent continuer à appeler des sous-commandes explicites telles que `ocr review` et `ocr scan` ; une commande `ocr` seule n'est pas un point d'entrée pour les scripts.

Dans l'espace de travail, utilisez les flèches pour vous déplacer, Entrée pour ouvrir, Ctrl+K pour rechercher une opération et `q` pour quitter. L'écran d'accueil liste Review changes, Scan files, Sessions, Reports, Providers & models et les autres outils.

Pour voir quels fichiers une revue d'espace de travail inclurait sans appeler de modèle :

```bash
ocr review --preview
```

## Réviser du code {#review-code}

Ouvrez un dépôt Git et exécutez :

```bash
ocr review
```

Cette commande passe en revue les modifications indexées, non indexées et non suivies. Autres formes courantes :

```bash
ocr review --from main                 # this branch since main
ocr review --commit abc123             # one commit
ocr scan                               # whole files, no diff needed
ocr scan --path src                    # one directory
ocr review --format json --output out.json
```

Pour reprendre une revue interrompue :

```bash
ocr session list
ocr review --from main --resume <session-id>
```

## Distribution amont {#upstream-distribution}

Le package npm, la formule Homebrew, les scripts d'installation, l'action GitHub réutilisable et les extensions d'éditeur publiées installent tous la version amont Alibaba, pas ce fork :

```bash
npm install -g @alibaba-group/open-code-review
brew install open-code-review
curl -fsSL https://open-codereview.ai/install.sh | sh
```

Ils sont utiles lorsque vous voulez la version amont. Ne les utilisez pas si vous avez besoin du code de ce fork. Le site de documentation amont est <https://open-codereview.ai>.

## Documentation

Les sources du site se trouvent dans ce dépôt :

- [Installation](../../pages/src/content/docs/en/installation.md)
- [Démarrage rapide](../../pages/src/content/docs/en/quickstart.md)
- [Configuration](../../pages/src/content/docs/en/configuration.md)
- [Référence CLI](../../pages/src/content/docs/en/cli-reference.md)
- [Règles de revue](../../pages/src/content/docs/en/review-rules.md)
- [Intégrations](../../pages/src/content/docs/en/integrations/coding-agents.md)
- [FAQ](../../pages/src/content/docs/en/faq.md)

Pour compiler le site localement, voir [pages/README.md](../../pages/README.md). Le déploiement du site public est limité au dépôt amont ; ce fork ne le publie pas.

## Licence {#license}

Apache-2.0. Voir [LICENSE](../../LICENSE).
