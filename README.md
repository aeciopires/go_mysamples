<!-- TOC -->

- [go_mysamples](#go_mysamples)
  - [Comece aqui](#comece-aqui)
  - [Como funciona](#como-funciona)
  - [Trilha de aprendizado](#trilha-de-aprendizado)
  - [Go para DevOps e Cloud](#go-para-devops-e-cloud)
  - [Documentação](#documentação)
  - [Estrutura do repositório](#estrutura-do-repositório)
  - [Material legado (`src/`)](#material-legado-src)
  - [Go no Docker](#go-no-docker)
  - [Links para aprender Go](#links-para-aprender-go)
  - [Desafios](#desafios)
  - [Desenvolvedores](#desenvolvedores)
  - [Licença](#licença)

<!-- TOC -->

# go_mysamples

[![Codeac.io](https://static.codeac.io/badges/2-231147601.svg)](https://app.codeac.io/github/aeciopires/go_mysamples)

<img src="docs/images/gopher-frontpage.png" alt="O Go gopher" width="110" align="right">

Uma trilha **para iniciantes** da linguagem [Go](https://go.dev), em
português do Brasil: do "olá, mundo" até o uso de Go no **dia a dia de quem
trabalha com infraestrutura** - ferramentas de linha de comando, health
checks, logs estruturados, exporters para o Prometheus, AWS SDK e imagens
de container mínimas.

- **22 lições** em ordem, cada uma com **analogias**, **diagramas**, código
  executável, **testes** e exercícios.
- Tudo verificado: o código compila e passa nos testes com Go 1.27, as
  mensagens de erro foram reproduzidas e as explicações citam fontes
  oficiais.
- Funciona em Ubuntu, macOS e Windows (WSL2); versões gerenciadas com
  [mise](https://mise.jdx.dev); atalhos em um `Makefile`.

## Comece aqui

```bash
git clone https://github.com/aeciopires/go_mysamples.git
cd go_mysamples
mise trust && mise install      # Go 1.27, golangci-lint, Node.js (REQUIREMENTS.md)
make check                      # confere sistema e ferramentas
make test                       # roda todos os testes
make run LESSON=01 ARGS=Gopher  # Hello, Gopher!
```

Primeira vez? Siga [`REQUIREMENTS.md`, seção 0](REQUIREMENTS.md#0-do-zero-à-primeira-lição)
e depois a [trilha de aprendizado](docs/LEARNING-PATH.md).

## Como funciona

```mermaid
flowchart LR
    readme["README da lição<br/>analogia + diagrama"] --> code["main.go<br/>(código em en-US)"]
    code --> run["go run ./NN_topico"]
    code --> test["go test ./NN_topico<br/>(main_test.go)"]
    test --> ex["exercícios"]
    ex --> next(["próxima lição"])
    make["make run / test / coverage / lint"] -.->|"atalhos"| run
    make -.-> test
```

## Trilha de aprendizado

| Fase | Lições |
|---|---|
| 1 - Fundamentos | [01 olá, mundo](lessons/01_hello_world/README.md) · [02 variáveis e tipos](lessons/02_variables_types/README.md) · [03 controle de fluxo](lessons/03_control_flow/README.md) · [04 funções](lessons/04_functions/README.md) · [05 slices e maps](lessons/05_collections/README.md) · [06 structs e ponteiros](lessons/06_structs_methods/README.md) · [07 interfaces](lessons/07_interfaces/README.md) · [08 erros](lessons/08_errors/README.md) |
| 2 - Organização e qualidade | [09 pacotes e módulos](lessons/09_packages_modules/README.md) · [10 testes](lessons/10_testing/README.md) · [11 generics](lessons/11_generics/README.md) |
| 3 - Concorrência | [12 goroutines e channels](lessons/12_goroutines_channels/README.md) · [13 sync e context](lessons/13_sync_context/README.md) |
| 4 - **Go no dia a dia de DevOps/Cloud** | [14 CLI](lessons/14_cli_tool/README.md) · [15 YAML/JSON](lessons/15_files_config/README.md) · [16 HTTP](lessons/16_http_server_client/README.md) · [17 os/exec](lessons/17_exec_commands/README.md) · [18 slog](lessons/18_structured_logging/README.md) · [19 health checker](lessons/19_concurrent_health_checker/README.md) · [20 exporter Prometheus](lessons/20_prometheus_exporter/README.md) · [21 AWS SDK](lessons/21_aws_sdk_s3/README.md) · [22 build e containers](lessons/22_build_distribute/README.md) |

Detalhes de cada lição: [`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md).

## Go para DevOps e Cloud

Por que Go domina as ferramentas de infraestrutura (Kubernetes, Docker,
Terraform, Prometheus...), quando usar Bash, Python ou Go, as tarefas do
dia a dia mapeadas para as lições, receitas prontas e os próximos passos
no ecossistema (client-go, operators, providers de Terraform):
[`docs/DEVOPS-CLOUD.md`](docs/DEVOPS-CLOUD.md).

## Documentação

| Documento | Conteúdo |
|---|---|
| [`REQUIREMENTS.md`](REQUIREMENTS.md) | sistemas suportados, instalação, mise, atalhos do `Makefile`, Docker/floci |
| [`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md) | as 22 lições, fase a fase |
| [`docs/DEVOPS-CLOUD.md`](docs/DEVOPS-CLOUD.md) | Go no dia a dia de DevOps/Cloud |
| [`docs/TESTING.md`](docs/TESTING.md) | como os testes funcionam e como escrever um |
| [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) | como o repositório está organizado |
| [`docs/TROUBLESHOOTING.md`](docs/TROUBLESHOOTING.md) | sintomas, causas e soluções |
| [`docs/GLOSSARY.md`](docs/GLOSSARY.md) | glossário de termos |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | como contribuir |
| [`CHANGELOG.md`](CHANGELOG.md) | histórico de mudanças |
| [`CLAUDE.md`](CLAUDE.md) | regras para quem mantém o repositório (pessoas e assistentes de IA) |

## Estrutura do repositório

```text
.
├── lessons/     # as 22 lições (módulo Go)
├── tools/       # validador da documentação (módulo Go)
├── docs/        # documentação e imagens
├── scripts/     # check-deps, run-all, render-mermaid, pre-commit
├── src/         # material legado: os primeiros códigos do repositório
├── Makefile     # atalhos (make help)
└── mise.toml    # versões das ferramentas
```

## Material legado (`src/`)

A pasta [`src/`](src/) guarda os primeiros códigos deste repositório
(exercícios de cursos, desafios, exemplos de API). Ela foi mantida como
estava e não faz parte da trilha. Para executar um desses programas, entre
na pasta dele:

```bash
cd src/helloworld
go run helloworld.go
```

Alguns exemplos antigos têm o próprio `go.mod`; outros não, e podem
precisar de `go mod init <nome>` antes de compilar.

## Go no Docker

Sem instalar o Go, dá para executar uma lição com a
[imagem oficial `golang`](https://hub.docker.com/_/golang):

```bash
cd lessons
docker run --rm -v "$PWD":/usr/src/myapp -w /usr/src/myapp golang:1.27.1-trixie \
  go run ./01_hello_world Docker
# Hello, Docker!
```

Para gerar uma imagem pequena para produção, veja a
[lição 22](lessons/22_build_distribute/README.md).

## Links para aprender Go

Fontes oficiais:

- [go.dev](https://go.dev) - site oficial; [documentação](https://go.dev/doc/)
- [A Tour of Go](https://go.dev/tour/) - tutorial interativo
- [Effective Go](https://go.dev/doc/effective_go) e [especificação da linguagem](https://go.dev/ref/spec)
- [pkg.go.dev](https://pkg.go.dev) - documentação de todos os pacotes
- [Go Playground](https://go.dev/play/) - rodar Go no navegador

<details><summary>Lista original do autor (inclui materiais da comunidade, em inglês e português)</summary>

- https://www.freecodecamp.org/news/learn-golang-handbook/
- https://www.codecademy.com/catalog/subject/devops
- https://www.codecademy.com/catalog/language/go
- http://aprendago.com
- https://golang.org/doc
- https://golangr.com
- https://go.dev
- https://pkg.go.dev
- https://learn.go.dev
- https://www.geeksforgeeks.org/golang/?ref=lbp
- https://astaxie.gitbooks.io/build-web-application-with-golang/content/pt-br/
- https://medium.com/@denis_santos/primeiros-passos-com-golang-c3368f6d707a
- https://sensedia.com/conteudo/introducao-ao-golang/
- https://sensedia.com/conteudo/motivos-para-utilizar-go
- https://sensedia.com/conteudo/estrutura-da-linguagem-go
- https://www.linode.com/docs/development/go/install-go-on-ubuntu/
- https://tecadmin.net/install-go-on-macos/
- https://sourabhbajaj.com/mac-setup/Go/README.html
- https://tour.golang.org
- https://www.youtube.com/watch?v=YS4e4q9oBaU
- https://www.youtube.com/watch?v=Q0sKAMal4WQ
- https://www.youtube.com/watch?v=G3PvTWRIhZA
- https://www.youtube.com/watch?v=_MkQLDMak-4
- https://www.youtube.com/watch?v=JepHr8egvBI
- https://stackify.com/learn-go-tutorials
- https://golangbot.com
- https://www.tutorialspoint.com/go/index.htm
- https://www.guru99.com/google-go-tutorial.html
- http://www.golangbr.org/doc/codigo
- https://golang.org/doc/articles/wiki
- https://gobyexample.com
- https://hackr.io/tutorials/learn-golang
- https://hackernoon.com/basics-of-golang-for-beginners-6bd9b40d79ae
- https://medium.com/hackr-io/learn-golang-best-go-tutorials-for-beginners-deb6cab45867
- https://github.com/dariubs/GoBooks#readme
- https://www.digitalocean.com/community/books/how-to-code-in-go-ebook-pt
- https://dzone.com/articles/golang-tutorial-learn-golang-by-examples
- https://dzone.com/articles/structure-of-a-go-program 
- https://gobyexample.com/
- https://gowebexamples.com
- https://mholt.github.io/json-to-go/
- https://awesome-go.com/
- https://research.swtch.com/
- https://levelup.gitconnected.com/get-a-taste-of-concurrency-in-go-625e4301810f
- https://golang.org/doc/effective_go.html
- https://www.golangprograms.com/go-language.html
- https://golang.org/ref/spec
- https://golang.org/pkg/fmt/

</details>

## Desafios

Para praticar depois da trilha (sites da comunidade):

- https://exercism.org/tracks/go
- https://www.codewars.com/kata/search/go
- https://www.hackerrank.com/
- https://github.com/RajaSrinivasan/assignments
- https://github.com/cblte/100-golang-exercises
- https://gophercises.com/
- https://codingchallenges.fyi/blog/learn-go/
- https://labex.io/courses/go-practice-challenges
- https://www.codechef.com/practice/go
- https://medium.com/@prasgema/learn-golang-over-weekend-challenge-292fa89f80ca
- https://coderbyte.com/challenges?utm_campaign=NewHomepage
- https://gobyexample.com/

## Desenvolvedores

Desenvolvedor: Aécio dos Santos Pires<br>
Contato: http://blog.aeciopires.com/contato

## Licença

GPL-3.0 Aécio dos Santos Pires - veja [`LICENSE`](LICENSE).

As ilustrações do Go gopher em [`docs/images/`](docs/images/) são de Renée
French, licenciadas sob [Creative Commons Attribution 4.0](https://go.dev/doc/faq#gopher).
