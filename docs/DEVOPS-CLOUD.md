<!-- TOC -->

- [Go no dia a dia de DevOps e Cloud](#go-no-dia-a-dia-de-devops-e-cloud)
  - [Por que Go aparece tanto em infraestrutura](#por-que-go-aparece-tanto-em-infraestrutura)
  - [Bash, Python ou Go?](#bash-python-ou-go)
  - [Tarefas comuns e onde aprender](#tarefas-comuns-e-onde-aprender)
  - [Receitas rápidas](#receitas-rápidas)
    - [Esperar um serviço ficar pronto (com limite)](#esperar-um-serviço-ficar-pronto-com-limite)
    - [Rodar um comando por servidor, em paralelo e com limite](#rodar-um-comando-por-servidor-em-paralelo-e-com-limite)
    - [Uma ferramenta com health check embutido para imagens sem `curl`](#uma-ferramenta-com-health-check-embutido-para-imagens-sem-curl)
  - [Próximos passos no ecossistema](#próximos-passos-no-ecossistema)

<!-- TOC -->

# Go no dia a dia de DevOps e Cloud

## Por que Go aparece tanto em infraestrutura

Boa parte das ferramentas que um profissional de infraestrutura usa todos
os dias é escrita em Go - a linguagem principal de cada repositório abaixo,
segundo o próprio GitHub (consultado em outubro de 2026):

| Ferramenta | Repositório |
|---|---|
| Kubernetes | [kubernetes/kubernetes](https://github.com/kubernetes/kubernetes) |
| Docker Engine (Moby) | [moby/moby](https://github.com/moby/moby) |
| containerd | [containerd/containerd](https://github.com/containerd/containerd) |
| etcd | [etcd-io/etcd](https://github.com/etcd-io/etcd) |
| Helm | [helm/helm](https://github.com/helm/helm) |
| Terraform / OpenTofu | [hashicorp/terraform](https://github.com/hashicorp/terraform) / [opentofu/opentofu](https://github.com/opentofu/opentofu) |
| Vault | [hashicorp/vault](https://github.com/hashicorp/vault) |
| Prometheus | [prometheus/prometheus](https://github.com/prometheus/prometheus) |
| Grafana Loki | [grafana/loki](https://github.com/grafana/loki) |
| Traefik | [traefik/traefik](https://github.com/traefik/traefik) |

Isso não é coincidência. As características que você viu nas lições
resolvem problemas típicos de infraestrutura:

| Característica | Por que importa para DevOps/Cloud | Lição |
|---|---|---|
| Um binário único, estático | copiar para o servidor/container e pronto; sem runtime nem `pip install` | [22](../lessons/22_build_distribute/README.md) |
| Cross-compilação trivial | o mesmo código para Linux amd64/arm64, macOS e Windows | [22](../lessons/22_build_distribute/README.md) |
| Concorrência embutida | verificar centenas de hosts, contas ou endpoints em paralelo | [12](../lessons/12_goroutines_channels/README.md), [19](../lessons/19_concurrent_health_checker/README.md) |
| Biblioteca padrão forte | HTTP, JSON, criptografia, logs estruturados, sem dependências | [16](../lessons/16_http_server_client/README.md), [18](../lessons/18_structured_logging/README.md) |
| Tipagem estática e erros explícitos | menos falhas silenciosas em automações que mexem em produção | [08](../lessons/08_errors/README.md) |
| SDKs oficiais dos provedores | AWS, Google Cloud, Azure, Kubernetes | [21](../lessons/21_aws_sdk_s3/README.md) |
| Testes na ferramenta padrão | ferramentas internas com testes, como qualquer software | [10](../lessons/10_testing/README.md) |

## Bash, Python ou Go?

Não é uma competição - cada um tem o seu lugar. Um critério prático:

```mermaid
flowchart TD
    start(["preciso automatizar algo"]) --> small{"poucas linhas,<br/>só encadeia comandos?"}
    small -->|"sim"| bash["script Bash"]
    small -->|"não"| dist{"vai ser distribuído para outras pessoas/máquinas,<br/>rodar em container mínimo ou precisa de muita concorrência?"}
    dist -->|"sim"| go["Go"]
    dist -->|"não"| eco{"o time já mantém Python<br/>ou precisa de uma biblioteca só disponível nele?"}
    eco -->|"sim"| py["Python"]
    eco -->|"não"| go
```

Sinais de que um script Bash deveria virar Go: passou de ~100 linhas,
interpreta JSON com várias chamadas a `jq`, precisa de *retry*/timeout,
roda em várias plataformas ou ninguém tem coragem de alterá-lo sem testes.

## Tarefas comuns e onde aprender

| Tarefa do dia a dia | Como fazer em Go | Lição |
|---|---|---|
| CLI interna com flags, variáveis de ambiente e `-dry-run` | `flag`, `os.LookupEnv`, códigos de saída | [14](../lessons/14_cli_tool/README.md) |
| Validar/gerar YAML e JSON (manifests, `values.yaml`, configs) | struct tags, `go.yaml.in/yaml/v3`, `encoding/json`, gravação atômica | [15](../lessons/15_files_config/README.md) |
| Health check, webhook, API interna | `net/http`, `httptest`, desligamento gracioso | [16](../lessons/16_http_server_client/README.md) |
| Orquestrar `terraform`, `kubectl`, `helm`, `git` | `os/exec` com contexto e timeout | [17](../lessons/17_exec_commands/README.md) |
| Logs que o CloudWatch/Loki/Datadog entendem | `log/slog` em JSON | [18](../lessons/18_structured_logging/README.md) |
| Smoke test pós-deploy de muitos endpoints | `errgroup.SetLimit`, `http.Client` com timeout | [19](../lessons/19_concurrent_health_checker/README.md) |
| Métricas de algo que não tem exporter | `prometheus/client_golang`, `Collector` | [20](../lessons/20_prometheus_exporter/README.md) |
| Inventário, custo e auditoria na nuvem | AWS SDK for Go v2, paginação, fakes nos testes | [21](../lessons/21_aws_sdk_s3/README.md) |
| Distribuir a ferramenta para o time / empacotar em imagem | `GOOS`/`GOARCH`, `-ldflags -X`, Dockerfile multi-stage | [22](../lessons/22_build_distribute/README.md) |

## Receitas rápidas

Todas reutilizam código das lições.

### Esperar um serviço ficar pronto (com limite)

Combina o `WaitUntil` da [lição 03](../lessons/03_control_flow/README.md)
com o `Check` da [lição 16](../lessons/16_http_server_client/README.md):

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancel()
client := &http.Client{Timeout: 5 * time.Second}
for {
	if code, err := Check(ctx, client, "http://svc.internal/readyz"); err == nil && code == http.StatusOK {
		break
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("service not ready: %w", ctx.Err())
	case <-time.After(5 * time.Second):
	}
}
```

### Rodar um comando por servidor, em paralelo e com limite

Combina [lição 17](../lessons/17_exec_commands/README.md) e
[lição 19](../lessons/19_concurrent_health_checker/README.md):

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(5)
for i, host := range hosts {
	g.Go(func() error {
		res, err := Run(ctx, 30*time.Second, "ssh", host, "uptime")
		outputs[i] = res.Stdout
		return err // the first error cancels ctx for the others
	})
}
err := g.Wait()
```

### Uma ferramenta com health check embutido para imagens sem `curl`

A [lição 22](../lessons/22_build_distribute/README.md) gera imagens
*distroless*, que não têm shell nem `curl`. O modo `-check` da
[lição 16](../lessons/16_http_server_client/README.md) permite que o
próprio binário faça o health check:

```text
HEALTHCHECK CMD ["/app", "-check", "http://127.0.0.1:8080/healthz"]
```

(Sintaxe da instrução `HEALTHCHECK` na
[referência do Dockerfile](https://docs.docker.com/reference/dockerfile/#healthcheck).
Orquestradores como o Kubernetes usam as próprias *probes* em vez dela.)

## Próximos passos no ecossistema

Bibliotecas e projetos oficiais para quando você terminar a trilha:

| Quero... | Ponto de partida |
|---|---|
| Falar com o Kubernetes a partir de Go | [kubernetes/client-go](https://github.com/kubernetes/client-go) |
| Escrever um operator/controller | [kubebuilder](https://book.kubebuilder.io/) e [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) |
| Escrever um provider de Terraform | [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework) |
| Infraestrutura como código em Go | [Pulumi - Go](https://www.pulumi.com/docs/iac/languages-sdks/go/) |
| Outras nuvens | [Google Cloud Go](https://github.com/googleapis/google-cloud-go) e [Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go) |
| CLIs com subcomandos | [spf13/cobra](https://github.com/spf13/cobra) |
| Traces e métricas padronizados | [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/) |
| Publicar binários para várias plataformas | [GoReleaser](https://goreleaser.com/) |
| Testes de carga | [Grafana k6](https://grafana.com/docs/k6/latest/) (escrito em Go, scripts em JavaScript) |

Fontes sobre o uso de Go em nuvem e DevOps, do próprio projeto:
[Go for Cloud & Network Services](https://go.dev/solutions/cloud) e
[Go for DevOps & Site Reliability Engineering](https://go.dev/solutions/devops).
