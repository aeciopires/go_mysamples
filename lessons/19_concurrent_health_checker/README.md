<!-- TOC -->

- [Lição 19 - Verificador de saúde concorrente](#lição-19---verificador-de-saúde-concorrente)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [`errgroup` e `SetLimit`](#errgroup-e-setlimit)
    - [Saudável ou não](#saudável-ou-não)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 19 - Verificador de saúde concorrente

## Visão geral

Esta lição junta o que você viu até aqui em uma ferramenta útil de
verdade: um verificador que consulta **muitos endpoints HTTP ao mesmo
tempo**, com **limite de concorrência**, **timeout por requisição**,
imprime uma **tabela** e sai com **código diferente de zero** se algum
endpoint estiver com problema. Dá para usar depois de um deploy, em um job
agendado ou como etapa de pipeline.

## O que você vai aprender

- Limitar a concorrência com [`errgroup.Group.SetLimit`](https://pkg.go.dev/golang.org/x/sync/errgroup#Group.SetLimit).
- Manter a ordem dos resultados mesmo com goroutines terminando em qualquer ordem.
- Ler uma lista de URLs de um arquivo com `bufio.Scanner` (ignorando comentários).
- Formatar colunas alinhadas com [`text/tabwriter`](https://pkg.go.dev/text/tabwriter).
- `flag.Duration` para receber timeouts como `2s`, `500ms`.
- Testar concorrência medindo o máximo de requisições simultâneas em um servidor de teste.

## Analogia

É uma **equipe de fiscais** vistoriando lojas de um shopping:

- **Sem limite**, você mandaria um fiscal para cada loja ao mesmo tempo -
  com 5.000 lojas, você congestiona os corredores (abre milhares de
  conexões, estoura limites de arquivos abertos ou é bloqueado pelo
  servidor).
- **Com `SetLimit(10)`** há **10 crachás de fiscal**: um fiscal só entra
  quando outro devolve o crachá. O trabalho continua rápido, mas
  controlado.
- O **timeout** é a regra "se a loja não abrir a porta em 5 segundos, anote
  `FAIL` e siga para a próxima".
- O relatório final sai **na ordem da lista**, não na ordem em que os
  fiscais voltaram, porque cada fiscal escreve na **sua linha** da
  planilha.

## Conceitos

```mermaid
flowchart LR
    urls["URLs<br/>(argumentos e/ou -file)"] --> g["errgroup com SetLimit(N)"]
    g --> s1["checkOne(url 1)"]
    g --> s2["checkOne(url 2)"]
    g --> s3["...no máximo N ao mesmo tempo"]
    s1 --> res["results[i]<br/>(cada goroutine escreve no seu índice)"]
    s2 --> res
    s3 --> res
    res --> table["PrintTable<br/>(text/tabwriter)"]
    table --> code{"algum FAIL?"}
    code -->|"sim"| e1["exit 1"]
    code -->|"não"| e0["exit 0"]
```

### `errgroup` e `SetLimit`

[`golang.org/x/sync/errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup)
é mantido pelo projeto Go (os módulos `golang.org/x/...` ficam fora da
biblioteca padrão, com regras de compatibilidade mais flexíveis).
`g.SetLimit(n)` faz `g.Go(...)` **bloquear** enquanto houver `n`
goroutines ativas. Aqui cada função retorna `nil`, porque um endpoint fora
do ar é um **resultado**, não um motivo para interromper as outras
verificações.

### Saudável ou não

`Result.Healthy()` considera saudável um status **2xx ou 3xx** sem erro de
rede. O `http.Client` segue redirecionamentos por padrão (até 10, segundo a
documentação de [`http.Client`](https://pkg.go.dev/net/http#Client)), então
um `301` normalmente chega como o status final do destino.

## Código

- [`main.go`](main.go) - `Result`, `ReadURLs`, `CheckAll` (errgroup +
  limite), `checkOne`, `PrintTable` e `run` (flags `-file`,
  `-concurrency`, `-timeout`).
- [`testdata/endpoints.txt`](testdata/endpoints.txt) - três URLs públicas
  da documentação do Go.
- [`main_test.go`](main_test.go) - um servidor `httptest` que conta quantas
  requisições estão em andamento prova que o limite é respeitado; também
  testa timeout, URL inválida, a tabela e os códigos de saída. **Nenhum
  teste acessa a internet.**

## Executar

```bash
cd lessons
go run ./19_concurrent_health_checker -file 19_concurrent_health_checker/testdata/endpoints.txt
```

```text
STATUS  CODE  TIME   URL
OK      200   525ms  https://go.dev
OK      200   336ms  https://pkg.go.dev
OK      200   154ms  https://proxy.golang.org
```

(Os tempos dependem da sua rede.) Com um endpoint inexistente:

```bash
go run ./19_concurrent_health_checker -concurrency 2 -timeout 2s https://go.dev https://example.invalid
# STATUS  CODE  TIME   URL
# OK      200   399ms  https://go.dev
# FAIL    -     23ms   https://example.invalid
# 1 of 2 endpoint(s) unhealthy
```

`.invalid` é um domínio de topo reservado que nunca resolve
([RFC 2606](https://www.rfc-editor.org/rfc/rfc2606)), ideal para exemplos.

## Uso no dia a dia

- **Smoke test pós-deploy**: liste os endpoints de saúde de todos os
  serviços e rode no fim do pipeline.
- **Auditoria de certificados ou DNS**: troque `checkOne` por uma conexão
  TLS e leia a data de expiração do certificado (`crypto/tls`).
- **Varreduras em massa** de qualquer coisa com I/O - instâncias, buckets,
  repositórios - sempre com limite de concorrência para não ser
  bloqueado por *rate limits* das APIs.

## Testes

```bash
cd lessons
go test -race -v ./19_concurrent_health_checker
```

## Exercícios

1. Adicione `-output json` para imprimir os resultados como JSON (lição 15)
   - útil para outra ferramenta consumir.
2. Adicione `-retries 2`: tente de novo endpoints com falha, com uma pausa
   entre as tentativas.
3. Mude `Healthy` para considerar saudável só um conjunto de status
   configurável (`-expect 200,204`).

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `too many open files` | milhares de goroutines abrindo conexões ao mesmo tempo | limite a concorrência (`SetLimit`) |
| resultados em ordem aleatória | goroutines anexando em um slice compartilhado | pré-aloque `results` e escreva em `results[i]` |
| *data race* ao anexar resultados | `append` concorrente no mesmo slice | índice próprio por goroutine, mutex ou channel |
| a ferramenta "trava" em um endpoint | cliente sem timeout | `http.Client{Timeout: ...}` e contexto na requisição |

## Referências

- [Pacote `golang.org/x/sync/errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [`http.Client`](https://pkg.go.dev/net/http#Client)
- [Pacote `text/tabwriter`](https://pkg.go.dev/text/tabwriter)
- [`bufio.Scanner`](https://pkg.go.dev/bufio#Scanner)
- [Blog: Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [RFC 2606 - Reserved Top Level DNS Names](https://www.rfc-editor.org/rfc/rfc2606)
