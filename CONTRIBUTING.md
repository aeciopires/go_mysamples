<!-- TOC -->

- [Contribuindo](#contribuindo)
  - [Regras básicas](#regras-básicas)
  - [Preparando o ambiente](#preparando-o-ambiente)
    - [Hook de pre-commit (opcional)](#hook-de-pre-commit-opcional)
  - [Fluxo de desenvolvimento](#fluxo-de-desenvolvimento)
  - [Adicionando uma lição](#adicionando-uma-lição)
  - [Atualizando versões](#atualizando-versões)
  - [Abrindo um pull request](#abrindo-um-pull-request)
  - [Reportando problemas](#reportando-problemas)

<!-- TOC -->

# Contribuindo

Obrigado pelo interesse! Contribuições de qualquer tamanho são bem-vindas:
um erro de digitação, uma explicação mais clara, uma analogia melhor, um
exercício novo, uma correção de código ou uma lição nova.

## Regras básicas

1. **Não invente nada.** APIs, comandos, mensagens de erro, números e
   comportamentos vêm de fontes oficiais consultadas e foram verificados
   executando - veja [`CLAUDE.md`, seção 4](CLAUDE.md#4-não-invente-nada-o-guardrail-principal).
2. **Documentação em pt-BR; código e comentários em en-US.**
3. **Todo código tem testes**, que rodam sem rede, Docker ou credenciais, e
   a cobertura total não cai abaixo de 80%.
4. **Siga o contrato da lição** - [`CLAUDE.md`, seção 3](CLAUDE.md#3-o-contrato-de-uma-lição).
5. Não altere a pasta legada `src/` sem combinar antes em uma issue.

## Preparando o ambiente

Siga [`REQUIREMENTS.md`](REQUIREMENTS.md#0-do-zero-à-primeira-lição). Em
resumo:

```bash
git clone git@github.com:aeciopires/go_mysamples.git
cd go_mysamples
mise trust && mise install
make check
make test
```

Recomendado no VS Code: as extensões
[Go](https://marketplace.visualstudio.com/items?itemName=golang.Go),
[markdownlint](https://marketplace.visualstudio.com/items?itemName=DavidAnson.vscode-markdownlint)
e [Markdown All in One](https://marketplace.visualstudio.com/items?itemName=yzhang.markdown-all-in-one).
Os sumários são gerados por `make docs-toc`, não por extensões.

Configure a autenticação SSH no GitHub:
[Adding a new SSH key to your GitHub account](https://docs.github.com/authentication/connecting-to-github-with-ssh/adding-a-new-ssh-key-to-your-github-account).

### Hook de pre-commit (opcional)

Crie os links simbólicos (a cada novo clone):

```bash
ln -sf "$(pwd)/scripts/pre-commit.sh" .git/hooks/pre-commit
ln -sf "$(pwd)/scripts/pre-commit.sh" .git/hooks/pre-push
```

O hook formata `lessons/` e `tools/` com `gofmt` e roda `make vet
test-short docs-check`.

## Fluxo de desenvolvimento

```bash
cd lessons
go run ./NN_topico                   # executar
go test -race -cover ./NN_topico     # testar
cd ..
make docs-toc docs-check             # sumários e links
make diagrams                        # diagramas Mermaid (precisa de Node.js)
make ci                              # tudo o que o pull request precisa passar
```

Como os testes funcionam: [`docs/TESTING.md`](docs/TESTING.md).

## Adicionando uma lição

1. Leia [`CLAUDE.md`](CLAUDE.md) e uma lição parecida.
2. Crie `lessons/NN_topico/` com o próximo número livre: `main.go`,
   `main_test.go` e `README.md` (as seções obrigatórias estão no
   `CLAUDE.md`, seção 3).
3. Reproduza cada mensagem de erro que for documentar.
4. Adicione a lição a [`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md) e ao
   [`README.md`](README.md); se for de DevOps/Cloud, também a
   [`docs/DEVOPS-CLOUD.md`](docs/DEVOPS-CLOUD.md).
5. Adicione uma entrada em "Unreleased" no [`CHANGELOG.md`](CHANGELOG.md).
6. `make ci`.

## Atualizando versões

1. Ferramentas: confira com `mise ls-remote go` / `mise ls-remote golangci-lint`
   e atualize [`mise.toml`](mise.toml), a linha `go` dos `go.mod` e o
   [`scripts/check-deps.sh`](scripts/check-deps.sh).
2. Dependências: `cd lessons && go get <módulo>@<versão> && go mod tidy`.
3. Imagens Docker: confira a tag no Docker Hub antes de mudar o
   `Dockerfile` da lição 22.
4. Rode `make ci`, revise os READMEs que citam versões ou saídas
   (`grep -rn "1.27" --include=*.md .`) e registre no `CHANGELOG.md`.

## Abrindo um pull request

```bash
git checkout -b minha-mudanca
# ... mudanças ...
make ci
git push --set-upstream origin minha-mudanca
```

Abra o pull request para a branch `master`
([como criar um pull request a partir de um fork](https://docs.github.com/pull-requests/collaborating-with-pull-requests/proposing-changes-to-your-work-with-pull-requests/creating-a-pull-request-from-a-fork)),
descreva o que mudou e como verificou. Depois do merge:

```bash
git checkout master
git pull origin master
git branch -d minha-mudanca
```

## Reportando problemas

Abra uma issue com: a lição, o comando executado, a saída completa, o
resultado de `make check` e `go version`.
