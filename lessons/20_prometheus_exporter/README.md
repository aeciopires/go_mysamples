<!-- TOC -->

- [Lição 20 - Exporter para o Prometheus](#lição-20---exporter-para-o-prometheus)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Métricas desta lição](#métricas-desta-lição)
    - [Collector "na hora do scrape"](#collector-na-hora-do-scrape)
    - [Registry próprio](#registry-próprio)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 20 - Exporter para o Prometheus

## Visão geral

O [Prometheus](https://prometheus.io/docs/introduction/overview/) coleta
métricas fazendo requisições HTTP periódicas (*scrape*) a um endpoint
`/metrics`. Um **exporter** é um programa que traduz o estado de algo - um
banco, um equipamento, um diretório - para esse formato. Nesta lição você
escreve um exporter que vigia um **diretório de backups**: quantos
arquivos há, o tamanho total e a data do arquivo mais novo, para um alerta
disparar quando os backups pararem de chegar.

## O que você vai aprender

- O formato de exposição de métricas e os tipos básicos (aqui, *gauges*).
- Implementar a interface `prometheus.Collector` (`Describe` e `Collect`).
- Por que ler o estado **na hora do scrape** em vez de em um laço em segundo plano.
- Boas práticas de nomes (`_bytes`, `_seconds`, prefixo do domínio) e labels.
- Um *registry* próprio com métricas do runtime Go e do processo.
- Testar métricas com o pacote `testutil` (`CollectAndCompare`, `CollectAndLint`).

## Analogia

- O Prometheus é um **leiturista da companhia de energia**: passa de tempos
  em tempos e anota o número do relógio. Ele não espera que você ligue para
  avisar - **ele vem buscar** (modelo *pull*).
- O exporter é o **relógio de luz** instalado na sua casa: mostra a leitura
  atual sempre que alguém olha.
- Ler o diretório **dentro do `Collect`** é como um relógio que mostra o
  consumo **no momento em que o leiturista olha**, não um número anotado
  há 10 minutos.
- O alerta "backups pararam" é o leiturista comparando: "a data do backup
  mais novo tem mais de 26 horas? Avise o plantão".

## Conceitos

```mermaid
sequenceDiagram
    participant P as "Prometheus"
    participant H as "promhttp handler (/metrics)"
    participant R as "registry"
    participant C as "BackupCollector"
    participant D as "diretório de backups"
    P->>H: GET /metrics (a cada scrape_interval)
    H->>R: Gather()
    R->>C: Collect(ch)
    C->>D: os.ReadDir(dir)
    D-->>C: arquivos, tamanhos, datas
    C-->>R: backup_up, backup_files, backup_size_bytes, backup_newest_file_timestamp_seconds
    R-->>H: métricas + go_* + process_*
    H-->>P: texto no formato de exposição
```

### Métricas desta lição

| Métrica | Tipo | Significado |
|---|---|---|
| `backup_up{dir}` | gauge | 1 se o diretório pôde ser lido, 0 se não |
| `backup_files{dir}` | gauge | quantidade de arquivos regulares |
| `backup_size_bytes{dir}` | gauge | soma dos tamanhos |
| `backup_newest_file_timestamp_seconds{dir}` | gauge | data de modificação do arquivo mais novo (Unix) |
| `go_*`, `process_*` | vários | runtime Go e processo (`collectors.NewGoCollector`, `NewProcessCollector`) |

Os nomes seguem o guia [Metric and label naming](https://prometheus.io/docs/practices/naming/):
unidades base (`bytes`, `seconds`) no sufixo e um prefixo de domínio
(`backup_`). Expor o *timestamp* do evento (e não "há quanto tempo") e calcular a
idade com `time() - metrica` é a recomendação "Timestamps, not time since"
do guia [Instrumentation](https://prometheus.io/docs/practices/instrumentation/).
Um alerta de exemplo (PromQL) - ajuste o limite à sua rotina:

```text
time() - backup_newest_file_timestamp_seconds > 26 * 3600
```

### Collector "na hora do scrape"

`BackupCollector` não guarda números: a cada `Collect` ele lê o diretório e
envia métricas constantes (`prometheus.MustNewConstMetric`). É o padrão
indicado pelo guia [Writing exporters](https://prometheus.io/docs/instrumenting/writing_exporters/)
("Metrics should only be pulled from the application when Prometheus
scrapes them").

### Registry próprio

`prometheus.NewRegistry()` em vez do registry global deixa explícito o que
é exposto e torna os testes independentes entre si.

## Código

- [`main.go`](main.go) - `BackupCollector`, `scan`, `NewHandler`
  (registry + `promhttp.HandlerFor`) e `run` com desligamento gracioso.
- [`main_test.go`](main_test.go) - cria arquivos com datas controladas
  (`os.Chtimes`) e compara a saída exata com `testutil.CollectAndCompare`;
  roda o *linter* de métricas com `testutil.CollectAndLint`.

Dependência: [`github.com/prometheus/client_golang`](https://pkg.go.dev/github.com/prometheus/client_golang)
v1.24.1 (versão mais recente quando a lição foi escrita).

## Executar

```bash
cd lessons
go run ./20_prometheus_exporter -dir /tmp -addr 127.0.0.1:9101
```

Em outro terminal:

```bash
curl -s 127.0.0.1:9101/metrics | grep '^backup_'
# backup_files{dir="/tmp"} 9
# backup_newest_file_timestamp_seconds{dir="/tmp"} 1.791070257e+09
# backup_size_bytes{dir="/tmp"} 44034
# backup_up{dir="/tmp"} 1
```

Os números dependem do conteúdo do diretório. Ctrl+C encerra o exporter.

## Uso no dia a dia

- **Exporters para o que não tem exporter**: idade de backups, filas de um
  sistema legado, licenças, quotas de um provedor, jobs de um agendador.
- **Instrumentar suas próprias ferramentas** (lição 16 + esta): contadores
  de requisições e histogramas de latência no mesmo `/metrics`.
- Antes de escrever um exporter, procure na lista oficial
  [Exporters and integrations](https://prometheus.io/docs/instrumenting/exporters/) -
  pode já existir um.

## Testes

```bash
cd lessons
go test -race -v ./20_prometheus_exporter
```

## Exercícios

1. Adicione `backup_oldest_file_timestamp_seconds`, atualize o teste
   `TestBackupCollector` e o `Describe`.
2. Aceite vários diretórios (`-dir /a -dir /b` ou separados por vírgula),
   usando o label `dir` para diferenciá-los.
3. Adicione um *counter* `backup_scrape_errors_total` que conte falhas de
   leitura (dica: `prometheus.NewCounter` como campo do collector, enviado
   em `Collect`).

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `panic: ... duplicate metrics collector registration attempted` | registrou o mesmo collector duas vezes (comum com o registry global em testes) | registry próprio por instância/teste |
| métrica com valor "velho" | valor atualizado em um laço separado, fora do scrape | leia o estado dentro de `Collect` |
| `CollectAndLint` reclama do nome | sem unidade ou com unidade não base (`_kb`, `_ms`) | use `_bytes`, `_seconds`, `_total` (counters) |
| explosão de séries (*cardinality*) | label com valores ilimitados (nome de arquivo, ID de usuário) | labels só com conjuntos pequenos e conhecidos |

## Referências

- [Prometheus: Writing exporters](https://prometheus.io/docs/instrumenting/writing_exporters/)
- [Prometheus: Metric and label naming](https://prometheus.io/docs/practices/naming/)
- [Prometheus: Metric types](https://prometheus.io/docs/concepts/metric_types/)
- [Prometheus: Instrumentation](https://prometheus.io/docs/practices/instrumentation/)
- [Pacote `prometheus`](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus), [`promhttp`](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/promhttp) e [`testutil`](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/testutil)
- [Prometheus: Exporters and integrations](https://prometheus.io/docs/instrumenting/exporters/)
