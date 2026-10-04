<!-- TOC -->

- [Solução de problemas](#solução-de-problemas)
  - [Por onde começar](#por-onde-começar)
  - [Ambiente e ferramentas](#ambiente-e-ferramentas)
  - [Compilação](#compilação)
  - [Testes](#testes)
  - [Execução](#execução)
  - [Docker e floci](#docker-e-floci)

<!-- TOC -->

# Solução de problemas

## Por onde começar

```mermaid
flowchart TD
    p(["algo deu errado"]) --> chk["make check<br/>(SO e ferramentas)"]
    chk --> where{"onde falhou?"}
    where -->|"instalação / versão"| s1["seção Ambiente e ferramentas"]
    where -->|"go build / go vet"| s2["seção Compilação"]
    where -->|"go test"| s3["seção Testes"]
    where -->|"programa rodando"| s4["seção Execução"]
    where -->|"Docker / floci"| s5["seção Docker e floci"]
    s2 --> lesson["e a tabela Erros comuns<br/>do README da lição"]
    s3 --> lesson
    s4 --> lesson
```

Cada README de lição tem uma tabela **Erros comuns** com as mensagens
exatas daquela lição - todas reproduzidas compilando ou executando código
com Go 1.27.1.

## Ambiente e ferramentas

| Sintoma | Causa provável | Solução |
|---|---|---|
| `go: command not found` | Go não instalado ou `mise` não ativado no shell | `mise install` e a linha `mise activate` do seu shell ([`REQUIREMENTS.md`, 3.3](../REQUIREMENTS.md#33---gerenciando-versões-com-mise)) |
| `go: go.mod requires go >= 1.27.1 (running go 1.26.5; GOTOOLCHAIN=local)` | Go mais antigo que o exigido | `mise install` na raiz; confira com `go version` |
| `mise ERROR Config files in .../mise.toml are not trusted` | o `mise` ainda não confia no arquivo do repositório | `mise trust` na raiz do repositório |
| `golangci-lint` reclama do formato do `.golangci.yml` | golangci-lint v1 instalado | `mise install` (o repositório usa a v2) |
| `make race` falha com erro de cgo/compilador C | o detector de corridas precisa de cgo e, no Linux, de um compilador C | `sudo apt-get install -y build-essential` |

## Compilação

| Sintoma | Causa provável | Solução |
|---|---|---|
| `go: cannot find main module, but found .git/config in ...` | comando rodado na raiz, onde não há `go.mod` | `cd lessons` (ou use os atalhos do `make`) |
| `declared and not used: x` / `"os" imported and not used` | Go não aceita variáveis locais e imports sem uso | remova ou use; `_` descarta valores |
| `missing go.sum entry for module providing package ...` | `go.sum` desatualizado | `make tidy` |
| `method must have no type parameters` | Go anterior a 1.27 compilando a lição 11 | atualize o Go |

## Testes

| Sintoma | Causa provável | Solução |
|---|---|---|
| `Example_main` falha com diferença de texto | a saída do programa mudou | atualize o comentário `// Output:` **se** a mudança for intencional |
| teste passa sozinho e falha com `-race` ou em máquina lenta | dependência de tempo ou de detalhe do runtime | teste propriedades, não valores exatos ([`TESTING.md`](TESTING.md#quando-um-teste-depende-de-tempo)) |
| `WARNING: DATA RACE` | acesso concorrente sem sincronização | lição [13](../lessons/13_sync_context/README.md) |
| `ok ... (cached)` e você quer rodar os testes de novo | o `go test` reaproveita resultados de pacotes que não mudaram | `go test -count=1 ./...` |
| `coverage ... is below 80%` em `make coverage` | código novo sem testes | escreva os testes; `SKIP_COVERAGE_CHECK=1` só para ver o relatório |

## Execução

| Sintoma | Causa provável | Solução |
|---|---|---|
| `bind: address already in use` | porta ocupada (lições 16 e 20) | use outra porta (`-addr 127.0.0.1:8081`) |
| `go run` mostra `exit status N` e o shell vê `1` | o `go run` não repassa o código de saída | compile com `go build` e rode o binário (lição 14) |
| ferramenta "trava" em uma chamada de rede | cliente HTTP sem timeout | `http.Client{Timeout: ...}` e contexto (lição 16) |
| `exec: "kubectl": executable file not found in $PATH` | ferramenta não instalada | instale-a; `go run ./17_exec_commands` lista o que existe |

## Docker e floci

| Sintoma | Causa provável | Solução |
|---|---|---|
| `Cannot connect to the Docker daemon` | Docker parado | inicie o Docker Desktop/Colima ou o serviço `docker` |
| `dial tcp: lookup <bucket>.localhost ... no such host` | SDK usando endereçamento virtual-hosted contra o floci | `-path-style` (lição [21](../lessons/21_aws_sdk_s3/README.md#path-style-x-virtual-hosted)) |
| porta 4566 em uso ao subir o floci | outro floci (ou LocalStack) já está rodando | use o que está rodando ou mapeie `-p 4577:4566` |
| chamadas indo para a AWS real | `AWS_ENDPOINT_URL` não exportada neste terminal | `env \| grep AWS_` antes de rodar |
| `exec /app: no such file or directory` na imagem | binário dinâmico (cgo) em imagem `distroless/static` | `CGO_ENABLED=0` (lição 22) |
| limite de downloads do Docker Hub | pulls anônimos têm limite por IP | `docker login` - veja [Docker Hub usage and limits](https://docs.docker.com/docker-hub/usage/) |
