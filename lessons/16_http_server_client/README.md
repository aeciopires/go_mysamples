<!-- TOC -->

- [Lição 16 - Servidor e cliente HTTP](#lição-16---servidor-e-cliente-http)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Padrões de rota (Go 1.22+)](#padrões-de-rota-go-122)
    - [Liveness x readiness](#liveness-x-readiness)
    - [Desligamento gracioso](#desligamento-gracioso)
    - [Cliente com timeout](#cliente-com-timeout)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 16 - Servidor e cliente HTTP

## Visão geral

Go traz na biblioteca padrão um servidor HTTP pronto para produção
([`net/http`](https://pkg.go.dev/net/http)). Nesta lição você cria um
serviço com os endpoints que todo orquestrador espera - **liveness**
(`/healthz`) e **readiness** (`/readyz`) -, uma pequena API JSON, um
**desligamento gracioso** ao receber `SIGTERM` e um **cliente HTTP com
timeout**. É o esqueleto de sidecars, webhooks, exporters e ferramentas
internas.

## O que você vai aprender

- `http.NewServeMux` com padrões de método e curingas (`GET /api/v1/services/{name}`, Go 1.22+).
- Handlers, `http.ResponseWriter`, códigos de status e respostas JSON.
- A diferença entre *liveness* e *readiness*.
- Desligamento gracioso com `signal.NotifyContext` e `Server.Shutdown`.
- Timeouts no servidor (`ReadHeaderTimeout`) e no cliente (`http.Client{Timeout: ...}`).
- Testar handlers com [`httptest`](https://pkg.go.dev/net/http/httptest), sem rede.

## Analogia

O serviço é uma **loja**:

- **Liveness** (`/healthz`) é a pergunta "**a loja existe e o atendente
  responde?**". Se não responder, o dono (Kubernetes, ECS) **reinicia** a
  loja.
- **Readiness** (`/readyz`) é a placa "**aberto / fechado**" na porta. A
  loja pode estar de pé (viva) mas ainda arrumando as prateleiras (não
  pronta): o shopping (o *load balancer*) só manda clientes quando a placa
  diz "aberto".
- **Desligamento gracioso** é **fechar a loja no fim do dia**: vira a placa
  para "fechado" (readiness falha), não deixa entrar ninguém novo, mas
  **atende quem já está no caixa** antes de apagar a luz. Desligar sem isso
  é apagar a luz com clientes lá dentro (requisições cortadas no meio).
- **Timeout no cliente** é desistir da fila depois de 5 minutos. O cliente
  padrão do Go (`http.Get`) **não tem timeout**: esperaria para sempre.

## Conceitos

```mermaid
sequenceDiagram
    participant O as "orquestrador (Kubernetes/ECS/systemd)"
    participant S as "Serve()"
    participant H as "requisições em andamento"
    O->>S: inicia o processo
    S->>S: net.Listen (a porta foi aberta)
    S->>S: ready = true
    O->>S: GET /readyz
    S-->>O: 200 ready
    O->>S: SIGTERM (vai parar)
    S->>S: ctx cancelado, ready = false
    S->>H: srv.Shutdown: para de aceitar conexões novas
    H-->>S: requisições em andamento terminam
    S-->>O: processo sai com código 0
```

### Padrões de rota (Go 1.22+)

```go
mux.HandleFunc("GET /healthz", a.handleHealth)
mux.HandleFunc("GET /api/v1/services/{name}", a.handleService) // r.PathValue("name")
mux.HandleFunc("POST /api/v1/echo", a.handleEcho)
```

Um método diferente do declarado recebe **405 Method Not Allowed**
automaticamente; uma rota inexistente recebe **404**
([blog: Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)).

### Liveness x readiness

| Endpoint | Pergunta | Se falhar, o orquestrador... |
|---|---|---|
| `/healthz` (liveness) | o processo está vivo? | reinicia o container |
| `/readyz` (readiness) | pode receber tráfego agora? | para de mandar tráfego, sem reiniciar |

Conceitos da documentação do Kubernetes:
[Configure Liveness, Readiness and Startup Probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/).

### Desligamento gracioso

`signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` devolve um
contexto cancelado quando chega Ctrl+C ou `SIGTERM` (o sinal que
Kubernetes, ECS e systemd enviam para parar um processo). Então
[`Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown) para de
aceitar conexões e espera as requisições ativas terminarem, até o prazo do
contexto que recebe.

### Cliente com timeout

```go
client := &http.Client{Timeout: 5 * time.Second}
req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
resp, err := client.Do(req)
defer resp.Body.Close()
```

Sempre feche o `Body` e, se não for ler, descarte-o (`io.Copy(io.Discard,
resp.Body)`) para a conexão poder ser reaproveitada.

## Código

- [`main.go`](main.go) - `App` (com `ready` atômico), `Routes`, os
  handlers, `writeJSON`, `Check` (cliente), `Serve` (início e desligamento
  gracioso) e `run`.
- [`main_test.go`](main_test.go) - `httptest.NewRecorder` para os handlers,
  `httptest.NewServer` para o cliente, timeout, desligamento gracioso e
  porta ocupada.

## Executar

Em um terminal:

```bash
cd lessons
go run ./16_http_server_client -addr 127.0.0.1:8080
# 2026/10/03 23:09:14 starting server on 127.0.0.1:8080
```

Em outro terminal:

```bash
curl -i 127.0.0.1:8080/healthz                     # HTTP/1.1 200 OK ... ok
curl -s 127.0.0.1:8080/api/v1/info                 # {"hostname":"...","version":"1.0.0"}
curl -s 127.0.0.1:8080/api/v1/services/billing     # {"service":"billing","status":"running"}
curl -s -X POST 127.0.0.1:8080/api/v1/echo -d '{"message":"hi"}'   # {"echo":"hi"}
curl -s -o /dev/null -w '%{http_code}\n' -X POST 127.0.0.1:8080/healthz   # 405

cd lessons && go run ./16_http_server_client -check http://127.0.0.1:8080/healthz
# check ok: 200
```

Volte ao primeiro terminal e aperte **Ctrl+C**: o log mostra
`server stopped` (desligamento gracioso).

## Uso no dia a dia

- **Health checks** e **readiness** de qualquer serviço que você escrever.
- O modo `-check` serve como **verificação pós-deploy** em um pipeline
  (código de saída 0 só com resposta 2xx) ou como `HEALTHCHECK` de uma
  imagem que não tem `curl` (como as imagens *distroless* da lição 22).
- **Webhooks** (receber eventos do GitHub, do Alertmanager, do Slack) e
  pequenas APIs internas.
- Clientes de APIs REST (de provedores de nuvem, do seu próprio time)
  sempre com **timeout** e **contexto**.

## Testes

```bash
cd lessons
go test -race -v ./16_http_server_client
```

`httptest.NewRecorder` testa um handler chamando `ServeHTTP` direto, sem
abrir porta; `httptest.NewServer` sobe um servidor real em uma porta
aleatória de `127.0.0.1` para testar o cliente.

## Exercícios

1. Adicione o endpoint `GET /api/v1/time` que devolva a hora UTC em
   RFC 3339 (`time.Now().UTC().Format(time.RFC3339)`).
2. Crie um *middleware* `func logging(next http.Handler) http.Handler` que
   registre método, caminho e duração de cada requisição com `log/slog`
   (lição 18).
3. Faça o servidor ficar "não pronto" durante os primeiros 2 segundos
   (simulando o aquecimento de um cache) e observe `/readyz` mudar de 503
   para 200.

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `listen tcp :8080: bind: address already in use` | outra aplicação usa a porta | use `-addr :8081` ou pare a outra aplicação |
| cliente trava para sempre | `http.Get`/`http.DefaultClient` sem timeout | `&http.Client{Timeout: ...}` e `NewRequestWithContext` |
| conexões acumulando | `resp.Body` não foi fechado | `defer resp.Body.Close()` |
| requisições cortadas no deploy | o processo sai sem `Shutdown` | trate `SIGTERM` com `signal.NotifyContext` e chame `srv.Shutdown` |
| `golangci-lint` (gosec): `G112: Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server` | servidor sem timeout de leitura de cabeçalho | defina `ReadHeaderTimeout` no `http.Server` |

## Referências

- [Pacote `net/http`](https://pkg.go.dev/net/http) e [`Server.Shutdown`](https://pkg.go.dev/net/http#Server.Shutdown)
- [Blog: Routing Enhancements for Go 1.22](https://go.dev/blog/routing-enhancements)
- [Pacote `net/http/httptest`](https://pkg.go.dev/net/http/httptest)
- [`signal.NotifyContext`](https://pkg.go.dev/os/signal#NotifyContext)
- [Kubernetes: Configure Liveness, Readiness and Startup Probes](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/)
