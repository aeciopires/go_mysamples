<!-- TOC -->

- [Lição 18 - Logs estruturados com slog](#lição-18---logs-estruturados-com-slog)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Logger, handler e nível](#logger-handler-e-nível)
    - [Por que stdout?](#por-que-stdout)
    - [Um detalhe do JSON: durações](#um-detalhe-do-json-durações)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 18 - Logs estruturados com slog

## Visão geral

Um log como `deployment failed for batch` é fácil de ler para uma pessoa e
difícil para uma máquina. Um log **estruturado** -
`{"level":"ERROR","msg":"deployment failed","app":"batch","err":"quota exceeded"}` -
pode ser filtrado e agregado por CloudWatch Logs Insights, Loki,
Elasticsearch ou Datadog (`app=batch AND level=ERROR`). Desde o Go 1.21 a
biblioteca padrão tem o pacote [`log/slog`](https://pkg.go.dev/log/slog)
para isso.

## O que você vai aprender

- Criar um `*slog.Logger` com saída JSON ou texto (`key=value`).
- Níveis (`Debug`, `Info`, `Warn`, `Error`) e filtrar por nível.
- Atributos: pares chave/valor, `slog.Int`, `slog.String`, `slog.Group`.
- `logger.With(...)`: atributos que aparecem em todas as linhas (serviço, versão, app).
- Configurar formato e nível por variáveis de ambiente (`LOG_FORMAT`, `LOG_LEVEL`).
- Testar logs decodificando o JSON gerado.

## Analogia

- Um log de texto livre é um **diário escrito à mão**: cada pessoa escreve
  de um jeito, e achar "todas as falhas do app batch em março" exige ler
  tudo.
- Um log estruturado é uma **planilha**: cada linha tem as mesmas colunas
  (`time`, `level`, `msg`, `app`...), e você filtra e soma com um clique.
- `logger.With("service", "deployer")` é o **carimbo** que você passa em
  todas as folhas antes de começar: ninguém esquece de preencher a coluna
  `service`.
- O **nível** é o **volume do rádio**: em produção você deixa em `INFO`;
  quando precisa investigar, aumenta para `DEBUG` (sem recompilar, só
  mudando `LOG_LEVEL`).

## Conceitos

```mermaid
flowchart LR
    code["logger.Info(msg, key, value)"] --> logger["*slog.Logger<br/>+ With(service, version, app)"]
    logger --> handler{"Handler<br/>(LOG_FORMAT)"}
    handler -->|"json (padrão)"| j["JSONHandler: uma linha JSON por evento"]
    handler -->|"text"| t["TextHandler: key=value"]
    lvl["HandlerOptions.Level<br/>(LOG_LEVEL)"] -.->|"descarta níveis abaixo"| handler
    j --> sink["stdout -> coletor de logs<br/>(CloudWatch, Loki, Datadog...)"]
```

### Logger, handler e nível

```go
opts := &slog.HandlerOptions{Level: slog.LevelInfo}
logger := slog.New(slog.NewJSONHandler(os.Stdout, opts)).With("service", "deployer", "version", "1.0.0")
logger.Info("deployment started", slog.Int("replicas", 3))
```

- O **handler** decide o formato e para onde vai a saída. A biblioteca
  padrão traz `JSONHandler` e `TextHandler`.
- O **nível** mínimo descarta mensagens menos importantes; `slog.Level`
  sabe ler `debug`, `info`, `warn`, `error` com `UnmarshalText` (veja
  `ParseLevel`).
- `slog.SetDefault(logger)` faz as funções do pacote (`slog.Info(...)`)
  usarem o seu logger.

### Por que stdout?

Em containers, a prática comum é escrever logs em **stdout/stderr** e
deixar a plataforma (Docker, Kubernetes, ECS) coletar. O programa não
precisa saber se os logs vão para CloudWatch ou Loki.

### Um detalhe do JSON: durações

No JSON, um `time.Duration` sai como número de **nanossegundos**
(`"duration":0` na saída abaixo, porque o passo é instantâneo); no texto
sai legível (`duration=0s`). Se a sua ferramenta de logs preferir
segundos, registre `slog.Float64("duration_seconds", d.Seconds())`.

## Código

- [`main.go`](main.go) - `ParseLevel`, `NewLogger` (JSON ou texto),
  `Deploy` (registra eventos em vários níveis, com `With` e `Group`) e
  `run`.
- [`main_test.go`](main_test.go) - escreve em um `bytes.Buffer`, decodifica
  cada linha como JSON e verifica campos - exatamente o que um coletor de
  logs faria.

## Executar

```bash
cd lessons
go run ./18_structured_logging
```

```json
{"time":"2026-10-03T23:10:35.046808657-03:00","level":"INFO","msg":"deployment started","service":"deployer","version":"1.0.0","app":"web","replicas":1,"image":{"repository":"nginx","tag":"1.29"}}
{"time":"2026-10-03T23:10:35.046952176-03:00","level":"WARN","msg":"single replica has no high availability","service":"deployer","version":"1.0.0","app":"web"}
{"time":"2026-10-03T23:10:35.046956642-03:00","level":"INFO","msg":"deployment finished","service":"deployer","version":"1.0.0","app":"web","duration":0}
{"time":"2026-10-03T23:10:35.046962175-03:00","level":"INFO","msg":"deployment started","service":"deployer","version":"1.0.0","app":"batch","replicas":8,"image":{"repository":"nginx","tag":"1.29"}}
{"time":"2026-10-03T23:10:35.04696579-03:00","level":"ERROR","msg":"deployment failed","service":"deployer","version":"1.0.0","app":"batch","err":"quota exceeded","max_replicas":5}
```

Formato texto e nível debug:

```bash
LOG_FORMAT=text LOG_LEVEL=debug go run ./18_structured_logging
# time=... level=DEBUG msg="rendering manifests" service=deployer version=1.0.0 app=web replicas=1
# time=... level=INFO msg="deployment started" ... image.repository=nginx image.tag=1.29
```

Os valores `nginx`/`1.29` são só texto de exemplo dentro do log - nenhuma
imagem é baixada.

## Uso no dia a dia

- Toda ferramenta ou serviço que roda em container/servidor: logs JSON em
  stdout, com `service`, `version` e um identificador da operação em todas
  as linhas.
- Consultas rápidas no terminal com `jq`:
  `go run ./18_structured_logging | jq -c 'select(.level=="ERROR")'`.
- Trocar o nível em produção por variável de ambiente, sem novo build.

## Testes

```bash
cd lessons
go test -v ./18_structured_logging
```

## Exercícios

1. Adicione `AddSource: true` às `HandlerOptions` e veja o campo `source`
   com arquivo e linha de cada log.
2. Gere um `request_id` aleatório por execução e coloque-o em todas as
   linhas com `logger.With`.
3. Use `slog.HandlerOptions.ReplaceAttr` para renomear `msg` para
   `message` (algumas ferramentas esperam esse nome).

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `!BADKEY` aparece no log | número ímpar de argumentos chave/valor (`logger.Info("msg", "app")`) | sempre pares: `"app", app` - ou use `slog.String(...)` |
| logs de debug não aparecem | nível mínimo é `INFO` | `LOG_LEVEL=debug` |
| JSON inválido no coletor | outra parte do programa usa `fmt.Println` em stdout | mande tudo pelo logger ou separe stdout de stderr |
| campos repetidos em toda chamada | passa `service`/`version` em cada linha | use `logger.With(...)` uma vez |

## Referências

- [Pacote `log/slog`](https://pkg.go.dev/log/slog)
- [Blog: Structured Logging with slog](https://go.dev/blog/slog)
- [`slog.HandlerOptions`](https://pkg.go.dev/log/slog#HandlerOptions)
- [`slog.Level.UnmarshalText`](https://pkg.go.dev/log/slog#Level.UnmarshalText)
