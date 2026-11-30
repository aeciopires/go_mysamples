<!-- TOC -->

- [CLAUDE.md](#claudemd)
  - [1. Sobre este repositório](#1-sobre-este-repositório)
  - [2. Estrutura de diretórios e arquivos](#2-estrutura-de-diretórios-e-arquivos)
  - [3. O contrato de uma lição](#3-o-contrato-de-uma-lição)
  - [4. Não invente nada: o guardrail principal](#4-não-invente-nada-o-guardrail-principal)
  - [5. Convenções de Markdown](#5-convenções-de-markdown)
  - [6. Convenções de Go](#6-convenções-de-go)
  - [7. Fluxo para criar ou alterar uma lição](#7-fluxo-para-criar-ou-alterar-uma-lição)
  - [8. O que não fazer](#8-o-que-não-fazer)
  - [9. Notas de ambiente](#9-notas-de-ambiente)

<!-- TOC -->

# CLAUDE.md

Guia para quem mantém ou amplia este repositório - pessoas ou assistentes
de código como o Claude Code. Leia antes de criar ou alterar uma lição.

## 1. Sobre este repositório

`go_mysamples` é uma trilha **pública e para iniciantes** de Go, do "olá,
mundo" ao uso de Go no dia a dia de quem trabalha com infraestrutura
(DevOps engineer, cloud architect). São 22 lições em `lessons/NN_topico/`,
cada uma com um programa executável, testes e um README com analogias,
diagramas, exercícios e referências oficiais.

- **Documentação em pt-BR**; **código, comentários, mensagens de log e de
  erro em en-US**.
- A pasta `src/` é o material legado (primeiros códigos do autor) e fica
  como está: não é reformatada, testada nem referenciada pelas regras
  abaixo.

## 2. Estrutura de diretórios e arquivos

```text
.
├── README.md, REQUIREMENTS.md, CONTRIBUTING.md, CHANGELOG.md, CLAUDE.md, LICENSE
├── mise.toml            # Go 1.27, golangci-lint 2.14, Node.js 26
├── Makefile             # atalhos - REQUIREMENTS.md seção 5
├── scripts/             # check-deps.sh, run-all.sh, render-mermaid.sh, pre-commit.sh
├── docs/                # LEARNING-PATH, DEVOPS-CLOUD, TESTING, ARCHITECTURE,
│   └── images/          #   TROUBLESHOOTING, GLOSSARY; ilustrações do gopher (CC BY 4.0)
├── lessons/             # módulo github.com/aeciopires/go_mysamples/lessons
│   ├── go.mod, go.sum, .golangci.yml
│   └── NN_topico/       # README.md, main.go, main_test.go (+ testdata/, subpacotes)
├── tools/               # módulo github.com/aeciopires/go_mysamples/tools
│   └── checkdocs/       # validador de Markdown (make docs-check / docs-toc)
└── src/                 # legado - não mexer
```

Uma lição nova recebe o **próximo número livre** e entra em
[`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md); lições existentes nunca
são renumeradas.

## 3. O contrato de uma lição

1. `lessons/NN_topico/main.go` é `package main`, executável com
   `go run ./NN_topico`. O comentário do pacote lista os comandos para
   executar e as **referências oficiais** consultadas.
2. A lógica fica em funções testáveis. A partir da lição 10, a `main` só
   chama `run(args, stdout, stderr) int` (ou equivalente com `ctx`).
3. `main_test.go` testa as funções e:
   - nas lições 01 a 09 e 11 a 13, tem um `Example_main` com a saída completa;
   - nas lições 10 e 14 a 22, testa a `run` (saída e código de saída).
4. Testes **não** usam rede externa, Docker nem credenciais. Rede local só
   via `httptest`; nuvem só via interfaces e fakes.
5. **Cobertura total nunca abaixo de 80%** (`make coverage`).
6. O `README.md` tem estas seções `##`, nesta ordem (o
   `tools/checkdocs` verifica): Visão geral, O que você vai aprender,
   Analogia, Conceitos, Código, Executar, Testes, Exercícios, Erros
   comuns, Referências. Seções extras podem ficar entre elas (as lições
   14 a 22 têm "Uso no dia a dia" entre Executar e Testes).
   - **Analogia**: pelo menos uma analogia do cotidiano para o conceito
     difícil da lição.
   - **Conceitos**: começa com um diagrama Mermaid.
   - **Executar**: comandos copiáveis e a saída real.
   - **Erros comuns**: mensagens **exatas**, reproduzidas compilando ou
     executando código (seção 4).

## 4. Não invente nada: o guardrail principal

1. **Toda API, flag, comando, comportamento, número e versão vem de uma
   fonte consultada**: [go.dev](https://go.dev) (especificação, release
   notes, blog, tutoriais, FAQ), [pkg.go.dev](https://pkg.go.dev),
   `go help <comando>`, `go doc <pacote>`, ou a documentação oficial do
   fornecedor (AWS, Prometheus, Kubernetes, Docker, mise, floci...).
   Não a memória.
2. **Verifique executando.** Código entra no repositório compilado e
   testado; comandos entram no README depois de rodados; mensagens de erro
   na tabela "Erros comuns" foram reproduzidas. O que for só da AWS real
   (não testável no floci) é marcado como tal, com a fonte.
3. **Comportamento observado é descrito como observado**: diga a versão, o
   sistema e o que aconteceu (ex.: "com o floci 2.1.0, no Ubuntu 22.04, o
   endereçamento virtual-hosted não resolveu").
4. **Números e versões são o conteúdo mais arriscado** (versões de
   módulos, tags de imagem, tamanhos, tempos): confira a fonte atual,
   registre a data e diga que podem mudar.
5. Prefira a **biblioteca padrão**. Uma dependência externa precisa de um
   motivo (ex.: YAML, Prometheus, AWS SDK), deve ser a versão estável mais
   recente e mantida, e entra em `CHANGELOG.md`.
6. Se uma página não carregar, tente outra fonte oficial; se algo continuar
   sem verificação, deixe de fora ou diga explicitamente que não foi
   verificado.

## 5. Convenções de Markdown

- Sumário entre marcadores `<!-- TOC -->` no topo de todo arquivo com mais
  de 3 seções. **Não escreva o sumário à mão**: rode `make docs-toc`.
- Âncoras seguem a regra do GitHub (minúsculas; só letras - inclusive
  acentuadas -, dígitos, espaço, `-` e `_`; espaço vira `-`).
- Links relativos para arquivos do repositório; `## Referências` no fim de
  cada README, só com fontes oficiais (fontes da comunidade, quando úteis,
  são identificadas como tal).
- **Diagramas em Mermaid** (` ```mermaid `), que o GitHub renderiza:
  `flowchart`, `sequenceDiagram` ou `stateDiagram-v2`; rótulos entre aspas
  duplas, `<br/>` para quebrar linha, sem aspas duplas dentro de rótulos e
  sem ids que sejam palavras-chave do Mermaid (`end`, `class`, `style`...).
  Um diagrama mostra só o que o código mostra. Rode `make diagrams` para
  pegar erros de sintaxe.
- Imagens só com licença compatível e atribuição (as do gopher: Renée
  French, CC BY 4.0, [Go FAQ](https://go.dev/doc/faq#gopher)).
- `make docs-check` precisa passar.

## 6. Convenções de Go

- `gofmt` (`make fmt`), `go vet` e `golangci-lint` v2 (`make lint`) sem
  avisos. Um `//nolint:<linter> // motivo` só com motivo explícito.
- Erros: devolva com contexto (`fmt.Errorf("...: %w", err)`); só a `main`
  (ou `run`) imprime e decide o código de saída.
- Clientes HTTP sempre com timeout e contexto; servidores com
  `ReadHeaderTimeout`.
- Comandos externos com `exec.CommandContext` e argumentos separados.
- Saída normal em stdout, erros em stderr.
- `go.mod` com a versão de Go do `mise.toml`; `make tidy` depois de mudar
  dependências.

## 7. Fluxo para criar ou alterar uma lição

1. Leia uma lição parecida (ex.: `01_hello_world` para fundamentos,
   `14_cli_tool` para ferramentas).
2. Consulte as fontes oficiais de tudo o que vai usar (seção 4).
3. Escreva `main.go` e `main_test.go`; `cd lessons && go test -race -cover ./NN_topico`.
4. Quebre o código de propósito e confirme que um teste falha.
5. Reproduza cada mensagem de erro que vai documentar.
6. Escreva o README; `make docs-toc docs-check diagrams`.
7. `make ci`.
8. Atualize `docs/LEARNING-PATH.md`, `README.md`, `CHANGELOG.md` (em
   "Unreleased") e, se for o caso, `docs/DEVOPS-CLOUD.md`,
   `docs/TROUBLESHOOTING.md` e `docs/GLOSSARY.md`.
9. Git: branch padrão `master`; **não faça commit nem push sem pedido
   explícito**.

## 8. O que não fazer

- Não invente API, flag, mensagem de erro, número ou comportamento.
- Não escreva documentação em en-US nem código/comentários em pt-BR.
- Não adicione testes que dependam de internet, Docker ou credenciais.
- Não deixe a cobertura cair abaixo de 80%, nem âncora quebrada ou
  sumário desatualizado.
- Não substitua um comando longo documentado por um alvo do `make` - os
  alvos são atalhos opcionais.
- Não altere `src/` nem `LICENSE` sem pedido.
- Não faça commit nem push sem pedido.

## 9. Notas de ambiente

Não há pipeline de CI configurado; `make ci` é o que um pipeline deve
rodar. As lições 21 e 22 precisam de Docker para **executar** (não para
testar). A primeira execução de `go test` baixa as dependências de
`proxy.golang.org`.

**Help do Makefile:** o `make help` (alvo padrão) do Makefile é autodocumentado: lista os alvos por seção e as variáveis que podem ser sobrescritas, lidos dos comentários `## Descrição`. Coloque `## Descrição` na linha de um alvo novo (`##@ Nome` inicia uma seção) e na linha acima de uma nova variável `VAR ?= valor` (na mesma linha o comentário adiciona espaços ao valor); explicações comuns usam um único `#`.
