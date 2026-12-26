# Cloud Native DevOps — Kubernetes, CI/CD, GitOps & Observability

A hands-on Cloud Native DevOps project demonstrating the complete application lifecycle, from development and containerization to automated CI/CD, Kubernetes orchestration, Infrastructure as Code, GitOps, and end-to-end observability.

A Go-based Telegram bot, built with Cobra and Telebot v4, serves as a demonstration application for implementing and validating modern DevOps practices.

The project integrates multi-platform Docker builds, GitHub Actions, Helm, Terraform, ArgoCD, FluxCD, and a comprehensive observability stack powered by OpenTelemetry, Prometheus, Fluent Bit, Grafana Loki, Tempo, and Grafana.

The observability implementation includes application metrics, centralized application and node logs, distributed tracing, W3C trace context propagation, and Grafana Dashboard as Code.


## Demo

### Grafana Observability Dashboard

![TGBOT Observability Dashboard](docs/screenshots/12-grafana-dashboard.png)

### End-to-End TraceID — Loki and Tempo Correlation

![Loki and Tempo Trace Correlation](docs/screenshots/11-trace-correlation.png)

The dashboard and trace correlation are provisioned through GitOps. See [Observability](#observability) for the architecture, queries and verification steps, and [Demonstration Evidence](#demonstration-evidence) for the remaining screenshots.

## Table of Contents

- [Technology Stack](#technology-stack)
- [Architecture](#architecture)
- [Repository Structure](#repository-structure)
- [Local Development](#local-development)
- [Build and Test](#build-and-test)
- [CI/CD Pipeline](#cicd-pipeline)
- [GitOps Deployment](#gitops-deployment)
- [Observability](#observability)
- [Troubleshooting](#troubleshooting)
- [Secrets Management](#secrets-management)
- [Demonstration Evidence](#demonstration-evidence)
- [Assignment Requirements](#assignment-requirements)

## Technology Stack

| Technology | Purpose |
|---|---|
| Go (Cobra, Telebot v4) | Application development and Telegram integration |
| Docker | Containerization |
| Docker Buildx | Multi-platform builds (AMD64 and ARM64) |
| GitHub Actions | CI/CD automation |
| GitHub Container Registry (GHCR) | Container image storage |
| Kubernetes (k3s) | Container orchestration |
| Helm | Application and infrastructure packaging |
| ArgoCD | Alternative GitOps application deployment |
| FluxCD | GitOps continuous delivery and observability stack deployment |
| Terraform | Infrastructure and FluxCD bootstrap |
| Colima | Local Kubernetes development environment |
| Kustomize | Declarative Kubernetes configuration and dashboard ConfigMap generation |
| cert-manager | TLS certificates for the OpenTelemetry admission webhook |
| OpenTelemetry Go SDK | Application metrics and tracing |
| OpenTelemetry Operator | Collector lifecycle management |
| OpenTelemetry Collector | Telemetry processing and export |
| Prometheus | Metrics collection and storage |
| Fluent Bit | Application and Kubernetes node log collection |
| Grafana Loki | Centralized log aggregation and storage |
| Grafana Tempo | Distributed trace storage and retrieval |
| Grafana | Observability dashboards and visualization |
| W3C Trace Context | Trace context propagation across HTTP requests |

## Architecture

### Application Delivery

GitHub Actions tests the application, builds and publishes multi-architecture images, and updates the image tag in the Helm configuration. A GitOps controller reconciles the desired state stored in Git with the Kubernetes cluster.

```mermaid
flowchart TD
    Dev[Developer] -->|Push to main| GH[GitHub Actions]
    GH --> Test[Go vet and tests]
    Test --> Build[Docker Buildx]
    Build -->|AMD64 and ARM64| GHCR[(GitHub Container Registry)]
    Build --> Update[Update Helm image tag]
    Update -->|Commit with skip ci| Repo[(GitHub Repository)]
    Repo --> Argo[ArgoCD - alternative]
    Repo --> Flux[FluxCD - observability environment]
    Argo --> K8s[Kubernetes]
    Flux --> K8s
    GHCR -->|Pull image| K8s
    K8s --> Bot[Telegram Bot]
```

> ArgoCD and FluxCD are alternative GitOps implementations. Use only one controller to manage a given application release in a cluster. The observability environment described in this README uses FluxCD, not ArgoCD.

### Observability Architecture

```mermaid
flowchart LR
    User[Telegram User] <-->|Telegram Bot API| Bot[tgbot]
    Git[(GitHub)] --> Flux[FluxCD]
    subgraph K8s[Colima Kubernetes - dev]
        Flux -.-> Bot
        Flux -.-> CM[cert-manager]
        Flux -.-> Operator[OpenTelemetry Operator]
        CM -. Webhook TLS .-> Operator
        Operator --> Collector[OpenTelemetry Collector]
        Flux -.-> FB[Fluent Bit DaemonSet]
        Flux -.-> Prom[(Prometheus)]
        Flux -.-> Loki[(Grafana Loki)]
        Flux -.-> Tempo[(Grafana Tempo)]
        Flux -.-> Grafana[Grafana]
        Bot -->|OTLP gRPC metrics and traces| Collector
        Bot -->|JSON stdout logs| FB
        Nodes[Kubernetes nodes] -->|Container logs and systemd journal| FB
        Prom -->|Scrape port 8889| Collector
        Collector -->|OTLP gRPC traces| Tempo
        FB -->|Log push| Loki
        Grafana -->|PromQL| Prom
        Grafana -->|LogQL| Loki
        Grafana -->|TraceID and TraceQL| Tempo
    end
```

Metrics, logs and traces follow independent pipelines. Grafana combines the three signals and uses TraceID to navigate between Loki and Tempo.

## Repository Structure

```text
.
├── .github/
│   └── workflows/
│       └── cicd.yaml
├── argocd/
│   └── application.yaml
├── clusters/
│   └── colima/
│       ├── flux-system/
│       ├── monitoring/
│       │   ├── collector/
│       │   │   ├── collector.yaml
│       │   │   └── kustomization.yaml
│       │   ├── dashboards/
│       │   │   └── tgbot.json
│       │   ├── namespace.yaml
│       │   ├── sources.yaml
│       │   ├── cert-manager.yaml
│       │   ├── otel-operator.yaml
│       │   ├── collector-sync.yaml
│       │   ├── prometheus.yaml
│       │   ├── loki.yaml
│       │   ├── tempo.yaml
│       │   ├── fluent-bit.yaml
│       │   ├── grafana.yaml
│       │   └── kustomization.yaml
│       ├── tgbot/
│       │   ├── helmrelease.yaml
│       │   ├── namespace.yaml
│       │   └── kustomization.yaml
│       └── kustomization.yaml
├── cmd/
│   ├── root.go
│   └── start.go
├── internal/
│   └── telemetry/
│       ├── telemetry.go
│       ├── telegram.go
│       └── telemetry_test.go
├── docs/
│   └── screenshots/
├── helm/
│   ├── templates/
│   ├── Chart.yaml
│   └── values.yaml
├── terraform/
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Local Development

The bot supports `/start`, `/help`, `/button`, inline button callbacks, and plain-text replies. Telegram updates are received using long polling.

Clone the repository and run the application locally:

```bash
git clone https://github.com/stan-rudyi/cloud-native-devops.git
cd cloud-native-devops

printf 'Enter Telegram Bot Token: '
read -rs TELE_TOKEN
printf '\n'
export TELE_TOKEN
export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
export OTEL_EXPORTER_OTLP_INSECURE=true
export DEPLOYMENT_ENVIRONMENT=local
go run . start
```

After stopping the process, run `unset TELE_TOKEN`. The environment variables above configure the local OTLP gRPC endpoint. To receive local telemetry using the deployed stack, forward the Collector port in another terminal:

```bash
kubectl --context colima -n monitoring port-forward svc/otel-collector 4317:4317
```

Without a reachable Collector, telemetry exports will fail. Use a dedicated development bot token if another instance is already running.

> **Important:** Only one long-polling instance may run per Telegram Bot Token. The Kubernetes Deployment uses `strategy: Recreate` and one replica to avoid Telegram `409 Conflict` errors during upgrades.

## Build and Test

| Command | Purpose |
|---|---|
| `make test` | Run Go vet and unit tests |
| `make build` | Build the application binary (defaults to Linux AMD64) |
| `make image` | Build a Docker image |
| `make version` | Print the current application version |
| `make image TARGETARCH=arm64` | Build a Linux ARM64 image |

Use the Go version specified in `go.mod`.

```bash
go test -count=1 -v ./...
helm lint ./helm
kubectl kustomize clusters/colima > /tmp/tgbot-manifests.yaml
```

## CI/CD Pipeline

The workflow is defined in [`.github/workflows/cicd.yaml`](.github/workflows/cicd.yaml). The primary delivery branch is `main`; the `monitoring` branch was used during observability development.

### Continuous Integration

1. Check out the repository and configure Go.
2. Run static checks and tests through `make test`.
3. Calculate the application version from the Git tag and commit SHA.
4. Authenticate with GitHub Container Registry.
5. Configure QEMU and Docker Buildx.
6. Build and push `linux/amd64` and `linux/arm64` images.

Images are published to `ghcr.io/stan-rudyi/cloud-native-devops`.

### Continuous Deployment

After a successful CI job, the CD job calculates the version, updates `image.tag` in `helm/values.yaml`, commits the updated file and pushes it to the repository. The automated commit contains `[skip ci]` to avoid recursive builds. Flux reconciles the new revision and deploys the published image.

Infrastructure-only changes can use `[skip ci]` when no application rebuild is needed. Changes to the Go application require a normal CI run.

## GitOps Deployment

The repository retains both GitOps deployment approaches. **Use Option 2 for the complete observability stack.**

### Shared Prerequisites and Credentials

Install Git, Docker, kubectl and Helm. For the local Flux environment also install Colima, Flux CLI and Terraform (if using Terraform bootstrap). Go and yq are useful for testing and configuration validation.

Obtain a Telegram Bot Token from BotFather. Select the intended Kubernetes context before creating resources. The following commands use the macOS default zsh shell and the `colima` context; adjust the context for a separate ArgoCD cluster.

```bash
kubectl --context colima create namespace tgbot \
  --dry-run=client -o yaml | kubectl --context colima apply -f -

printf 'Enter Telegram Bot Token: '
read -rs TELE_TOKEN
printf '\n'
printf 'TELE_TOKEN=%s\n' "$TELE_TOKEN" | \
  kubectl --context colima -n tgbot create secret generic tgbot-secret \
  --from-env-file=/dev/stdin \
  --dry-run=client -o yaml | kubectl --context colima apply -f -
unset TELE_TOKEN
```

The Secret is created separately from GitOps and is not committed to Git. If the GHCR image is private, configure a registry pull Secret and the chart's `imagePullSecrets` as well.

### Option 1 — ArgoCD (Application Deployment)

This option preserves the earlier application-only GitOps implementation. It requires a Kubernetes cluster with ArgoCD already installed, the Helm chart from this repository, and the `tgbot-secret` created in the target cluster.

With kubectl configured for that cluster:

```bash
kubectl config current-context
kubectl apply -f argocd/application.yaml
kubectl get applications -n argocd
kubectl get pods -n tgbot
```

ArgoCD monitors the repository and synchronizes the application configuration. It does not provision the Telegram Secret. This option does not deploy the complete monitoring stack; the instrumented application needs a reachable OTLP endpoint to export its telemetry.

### Option 2 — FluxCD + Terraform (Full Observability Deployment)

#### 1. Start Colima Kubernetes

```bash
colima start --kubernetes --cpu 4 --memory 4
kubectl --context colima get nodes -o wide
kubectl --context colima get storageclass
flux --context colima check --pre
```

The cluster should be ready and have the default `local-path` StorageClass. On a fresh cluster, create the application namespace and Secret using the shared credentials steps above before bootstrap.

#### 2. Bootstrap FluxCD

**Terraform — original bootstrap approach:** review the configuration in `terraform/`, provide its required variables and credentials, and ensure it targets the local `colima` context and the intended Git branch/path (`main`, `clusters/colima` for the final deployment).

```bash
cd terraform
terraform init
terraform plan
terraform apply
cd ..
```

Review the plan before applying. Do not apply a Terraform configuration that targets a different cluster or would recreate existing resources unintentionally.

**Alternative — Flux CLI bootstrap:** repository owners with sufficient GitHub permissions can bootstrap the same repository directly instead of Terraform. Do not run both bootstrap procedures for the same environment.

```bash
flux --context colima bootstrap github \
  --owner=stan-rudyi \
  --repository=tgbot \
  --branch=main \
  --path=clusters/colima \
  --personal \
  --token-auth=false
```

Provide GitHub credentials securely when required. For an already bootstrapped cluster, skip bootstrap and verify that `flux-system` tracks the branch containing the full monitoring configuration. During development this was `monitoring`; the commands above assume the completed work has been merged into `main`.

#### 3. Reconcile the Application and Monitoring Stack

```bash
flux --context colima reconcile kustomization flux-system \
  -n flux-system --with-source

flux --context colima reconcile kustomization otel-collector \
  -n flux-system --with-source

flux --context colima get kustomizations -A
flux --context colima get helmreleases -A
```

The application is managed by [`clusters/colima/tgbot/helmrelease.yaml`](clusters/colima/tgbot/helmrelease.yaml). The monitoring stack is defined in [`clusters/colima/monitoring/`](clusters/colima/monitoring/). Flux installs cert-manager before the OpenTelemetry Operator; the separate `otel-collector` Flux Kustomization waits for Operator readiness and applies the `OpenTelemetryCollector` custom resource.

#### 4. Verify the Deployment

```bash
kubectl --context colima get pods -A
kubectl --context colima -n monitoring get svc,pvc,daemonsets
kubectl --context colima get opentelemetrycollectors -A
kubectl --context colima -n monitoring rollout status deployment/otel-collector
kubectl --context colima -n tgbot rollout status deployment/tgbot
```

Verify that all required HelmReleases and Kustomizations are ready, the PVCs are bound, and Fluent Bit has a ready pod on every eligible cluster node. Then send `/start` to the bot.

## Observability

### Development Environment

| Resource | Configuration |
|---|---|
| Host | Apple MacBook Air M1 |
| Host RAM / SSD | 8 GB / 256 GB |
| Architecture | ARM64 |
| Colima VM | 4 CPU / 4 GiB RAM |
| Kubernetes | Single-node k3s |
| Container runtime | Docker |
| StorageClass | local-path |

The deployment is deliberately lightweight: one replica per storage backend, a single Collector and Grafana instance, Fluent Bit as a DaemonSet, local persistent volumes and approximately 24-hour retention for metrics, logs and traces. Extra Prometheus exporters, Alertmanager, Loki caches and external object storage are omitted. Prometheus also has a configured retention size limit.

| Persistent storage | Requested size |
|---|---:|
| Prometheus | 2 GiB |
| Loki | 3 GiB |
| Tempo | 2 GiB |
| Grafana | 1 GiB |

This is a local development setup, not a highly available production design. PVC requests and retention policies do not guarantee a hard bound on all disk usage; monitor available disk space and actual memory consumption.

### Monitoring Stack Versions

Versions used during the demonstrated deployment (Helm chart versions are distinguished from application versions):

| Component | Version |
|---|---|
| Colima | 0.10.3 |
| Kubernetes | 1.35.0+k3s1 |
| FluxCD | 2.10.2 |
| cert-manager | Helm chart 1.21.3 |
| OpenTelemetry Operator | Helm chart 0.129.1 |
| OpenTelemetry Collector Contrib | Image 0.129.1 |
| OpenTelemetry Go SDK | 1.38.0 |
| Prometheus | Helm chart 31.3.1 |
| Fluent Bit | Helm chart 0.54.0 |
| Grafana Loki | Helm chart 21.6.5 |
| Grafana Tempo | Helm chart 1.24.4 |
| Grafana | Helm chart 14.6.1 |

The versioned manifests and Go module files in the repository are the source of truth for the current desired state.

### Access Grafana

Retrieve the generated admin password locally:

```bash
kubectl --context colima -n monitoring get secret grafana \
  -o jsonpath='{.data.admin-password}' | base64 -d
echo
```

Forward the service to your workstation:

```bash
kubectl --context colima -n monitoring port-forward svc/grafana 3000:80
```

Open [Grafana](http://localhost:3000), sign in as `admin` with the generated password, and navigate to **Dashboards → TGBOT → TGBOT - Observability Dashboard**. The dashboard is also available at [http://localhost:3000/d/tgbot-observability](http://localhost:3000/d/tgbot-observability).

All three data sources are provisioned automatically:

| Data source | UID | In-cluster URL |
|---|---|---|
| Prometheus | `prometheus` | `http://prometheus-server.monitoring.svc.cluster.local` |
| Loki | `loki` | `http://loki.monitoring.svc.cluster.local:3100` |
| Tempo | `tempo` | `http://tempo.monitoring.svc.cluster.local:3200` |

### Application Instrumentation and Metrics

The OpenTelemetry Go SDK is initialized in `internal/telemetry/telemetry.go`. It creates metric instruments, a tracer provider, resource attributes (`service.name`, `service.version`, `deployment.environment.name`) and a graceful shutdown function. The bot's handlers are instrumented in `cmd/start.go`; outgoing Telegram API calls are instrumented in `internal/telemetry/telegram.go`.

The Colima HelmRelease supplies the OTLP endpoint `http://otel-collector.monitoring.svc.cluster.local:4317`, insecure transport for the local environment, and `DEPLOYMENT_ENVIRONMENT=dev`. Metrics are exported every 10 seconds; Prometheus scrapes the Collector's Prometheus exporter on port 8889 every 30 seconds. Trace sampling is 100% for development.

| Metric | Type | Description |
|---|---|---|
| `tgbot_updates_total` | Counter | Completed Telegram updates by command and status |
| `tgbot_commands_total` | Counter | Executed `/start`, `/help`, `/button` commands |
| `tgbot_errors_total` | Counter | Handler failures by command |
| `tgbot_request_duration_seconds_bucket` | Histogram buckets | Processing duration in seconds |
| `tgbot_active_requests` | Up/down counter | Currently active operations |
| `tgbot_info` | Gauge | Application information (resource attributes) |

In **Grafana → Explore → Prometheus**, use Code mode and run the following queries after generating some bot traffic:

| Purpose | PromQL |
|---|---|
| Collector availability | `up{job="otel-collector"}` |
| Discover application metrics | `{__name__=~"tgbot_.*"}` |
| Total updates | `sum(tgbot_updates_total)` |
| Updates by command | `sum by (command) (tgbot_updates_total)` |
| Errors | `sum(tgbot_errors_total) or vector(0)` |
| Updates per second | `sum(rate(tgbot_updates_total[5m]))` |
| Active operations | `sum(tgbot_active_requests)` |

P95 latency:

```promql
histogram_quantile(
  0.95,
  sum by (le) (rate(tgbot_request_duration_seconds_bucket[5m]))
)
```

Use `0.50` instead of `0.95` for P50. Counters are cumulative within a process lifetime, not all-time totals. The zero fallback for errors can also mask an absent time series, so check Collector availability and actual application telemetry separately.

### Centralized Logging

Fluent Bit runs as a DaemonSet with node tolerations, collects container logs from `/var/log/containers/*.log` and systemd journal entries, enriches container records with Kubernetes metadata, and sends both streams to Loki. Local state databases track read positions. The current demonstration uses a single node; the DaemonSet schedules on additional eligible nodes when present.

The application writes structured JSON logs to stdout using Go `slog`. Logs associated with spans include `trace_id`, `span_id`, timestamp, severity and operation context. Trace IDs are kept in log content rather than used as high-cardinality Loki labels.

In **Grafana → Explore → Loki**, use these LogQL queries:

```logql
{namespace="tgbot"}
```

```logql
{source="kubernetes"}
```

```logql
{source="node"}
```

```logql
{namespace="tgbot"} | json | trace_id != ""
```

To verify node logging, generate a test journal entry on the Colima VM:

```bash
colima ssh -- logger -t tgbot-observability \
  "Fluent Bit node logging test"
```

Find it in Loki with the time range set to **Last 15 minutes**:

```logql
{source="node", node="colima"} |= "Fluent Bit node logging test"
```

### End-to-End Distributed Tracing

A handled Telegram update starts a root span. The command handler and the outgoing Telegram API HTTP request create child spans with the same TraceID and distinct SpanIDs. Context is passed through the Go handlers and injected into the outbound `traceparent` header using W3C Trace Context.

```mermaid
flowchart TD
    Update[Telegram Update] --> Root[telegram.update - root span]
    Root --> Handler[command.start - child span]
    Handler --> Client[telegram.sendMessage - client span]
    Client -->|HTTP traceparent| API[Telegram Bot API]
    Root -. trace_id .-> Logs[Structured JSON logs]
    Handler -. trace_id .-> Logs
    Client -. trace_id .-> Logs
    Root -->|OTLP spans| Collector[OpenTelemetry Collector]
    Handler --> Collector
    Client --> Collector
    Collector --> Tempo[Grafana Tempo]
    Logs --> FB[Fluent Bit]
    FB --> Loki[Grafana Loki]
    Loki <-->|TraceID correlation in Grafana| Tempo
```

Example span hierarchy for `/start`:

```text
telegram.update
└── command.start
    └── telegram.sendMessage
```

The trace covers the instrumented application and its outgoing HTTP operation. Telegram's internal services and the long-polling transport itself are outside the per-update trace boundary. Sending `traceparent` does not imply that Telegram records or exports its own spans.

To demonstrate trace correlation:

1. Send `/start` to the bot in Telegram.
2. In Grafana Explore, select Loki and run `{namespace="tgbot"} | json | command="start"`.
3. Expand a record containing a TraceID and use **View Trace** to open Tempo, or copy the TraceID into Tempo's TraceID query.
4. Inspect the three related spans and their parent-child relationships. The TraceID should match the log record.
5. Use the provisioned trace-to-log navigation to find associated application logs.

The combined demonstration is captured in [11-trace-correlation.png](docs/screenshots/11-trace-correlation.png).

### Automated Trace Propagation Test

The test in [`internal/telemetry/telemetry_test.go`](internal/telemetry/telemetry_test.go) uses an in-memory span exporter and a local HTTP test server. It does not require real Telegram credentials or an active monitoring stack.

```bash
go test -count=1 -v ./internal/telemetry -run TestEndToEndTracePropagation
```

It verifies exactly three spans, the shared TraceID, correct parent-child relationships, HTTP `traceparent` propagation, log correlation and absence of the test token in captured logs. The full test suite runs through CI.

### Grafana Dashboard as Code

The dashboard definition is stored in [`clusters/colima/monitoring/dashboards/tgbot.json`](clusters/colima/monitoring/dashboards/tgbot.json). Kustomize generates the stable `tgbot-dashboard` ConfigMap, the Grafana Helm chart mounts it, and Grafana's file provider loads the dashboard automatically. UI updates are disabled so Git remains the source of truth.

| Panel | Source |
|---|---|
| Collector Status | Prometheus |
| Total Updates | Prometheus |
| Total Errors | Prometheus |
| P95 Latency | Prometheus |
| Telegram Update Rate | Prometheus |
| Updates by Command | Prometheus |
| Request Latency P50 / P95 | Prometheus |
| Active Requests | Prometheus |
| Application Logs - TraceID | Loki (linked to Tempo) |
| Kubernetes Node Logs | Loki |

Dashboard UID: `tgbot-observability`. Default time range: last 30 minutes. Refresh interval: 30 seconds.

To populate the dashboard, send `/start`, `/help`, `/button`, press the inline button and send several plain-text messages. Generate a test system log as described above. Verify that metrics appear, application logs have TraceIDs, and those IDs resolve to traces in Tempo.

## Troubleshooting

### Kubernetes, Flux and resource checks

```bash
flux --context colima get all -A
kubectl --context colima get pods -A
kubectl --context colima -n tgbot get deployments
helm --kube-context colima list -A
kubectl --context colima -n flux-system get pods
kubectl --context colima -n monitoring get events --sort-by=.lastTimestamp
kubectl --context colima top nodes
kubectl --context colima top pods -n monitoring
colima ssh -- free -h
```

### Application and telemetry logs

```bash
kubectl --context colima -n tgbot logs deployment/tgbot --tail=50
kubectl --context colima -n monitoring logs deployment/otel-collector --tail=50
kubectl --context colima -n monitoring logs daemonset/fluent-bit --tail=50
kubectl --context colima -n monitoring logs deployment/grafana --tail=50
```

| Symptom | Resolution or diagnostic |
|---|---|
| Bot `CreateContainerConfigError` | Check events and existence of `tgbot-secret` with the `TELE_TOKEN` key. |
| Telegram `409 Conflict` | Stop the other long-polling instance or use a separate development token. |
| OCI artifact `gzip: invalid header` | Verify the OCIRepository `layerSelector` selects `application/vnd.cncf.helm.chart.content.v1.tar+gzip` with `operation: copy`. |
| Loki Helm schema error for `minio` | The deployed Loki chart no longer accepts this key; keep filesystem storage and omit the old MinIO block. |
| Collector `ImagePullBackOff` | Inspect pod events and image availability for ARM64. The deployment pins the published Contrib image `0.129.1`. |
| Collector reconciliation timeout | Check the Deployment rollout and pod events; fixing the failing pod is preferable to simply increasing the timeout. |
| Prometheus target DOWN or missing metrics | Check Collector service port 8889, `up{job="otel-collector"}`, OTLP settings, and the deployed bot image. Allow for export and scrape intervals. |
| Missing Loki logs | Check Fluent Bit DaemonSet readiness, journal availability, output errors and the selected Grafana time range. |
| Trace not found | Copy the exact TraceID from a recent log; check Collector and Tempo connectivity and trace retention. |
| Dashboard missing | Check `tgbot-dashboard` ConfigMap, Grafana provisioning logs and HelmRelease status. |
| High memory usage | Check other running clusters and containers. Stop unused k3d clusters without deleting their data. |

After fixing a declarative configuration, commit and push it to the tracked branch, then reconcile Flux. Do not manually install a second copy of a GitOps-managed component.

## Secrets Management

- Never commit Telegram tokens, GitHub credentials, Grafana passwords, Terraform state containing secrets, or plaintext Kubernetes Secret manifests.
- Create the application Secret separately from GitOps synchronization. Kubernetes Secrets are not inherently encrypted merely because their data is base64-encoded.
- Avoid logging the full Telegram API URL because it contains the bot token. The instrumented outgoing API calls record the method, status and server address, not the complete URL or message payload.
- Review demonstration screenshots before publishing to avoid exposing credentials or private messages.
- The Helm application uses a non-root distroless container, a read-only root filesystem and dropped Linux capabilities. Local monitoring endpoints use internal ClusterIP services and local port forwarding; insecure OTLP and unauthenticated Loki are development-only choices.

## Demonstration Evidence

The two principal demonstration screenshots are shown at the top of this README. The remaining screenshots document deployment, telemetry and automated testing.

<details>
<summary>01 — FluxCD GitOps deployment</summary>

![Flux Kustomizations and HelmReleases](docs/screenshots/01-flux-ready.png)

</details>

<details>
<summary>02 — Kubernetes monitoring components</summary>

![Monitoring pods](docs/screenshots/02-monitoring-pods.png)

</details>

<details>
<summary>03 — Grafana data sources</summary>

![Prometheus, Loki and Tempo data sources](docs/screenshots/03-grafana-datasources.png)

</details>

<details>
<summary>04 — Prometheus Collector target</summary>

![Prometheus Collector target](docs/screenshots/04-prometheus-targets.png)

</details>

<details>
<summary>05 — Application logs</summary>

![Application logs](docs/screenshots/05-loki-application-logs.png)

</details>

<details>
<summary>06 — Kubernetes node logs</summary>

![Node logs](docs/screenshots/06-loki-node-logs.png)

</details>

<details>
<summary>07 — GitHub Actions CI/CD</summary>

![GitHub Actions](docs/screenshots/07-github-actions.png)

</details>

<details>
<summary>08 — Automated TraceID test</summary>

![Automated TraceID propagation test](docs/screenshots/08-trace-test.png)

</details>

<details>
<summary>09 — Application metrics</summary>

![Application metrics](docs/screenshots/09-tgbot-metrics.png)

</details>

<details>
<summary>10 — Structured logs with TraceID</summary>

![Structured JSON logs](docs/screenshots/10-structured-logs.png)

</details>

## Assignment Requirements

| Level / requirement | Implementation |
|---|---|
| Middle — Kubernetes development environment | Colima and k3s running the project's bot and monitoring services |
| Middle — Application and node logs | Fluent Bit DaemonSet and Grafana Loki |
| Senior — GitOps monitoring deployment | FluxCD HelmReleases, sources and Kustomizations |
| Senior — OpenTelemetry Operator | Operator-managed OpenTelemetry Collector custom resource |
| Senior — Application metric instrumentation | OpenTelemetry Go SDK and Prometheus |
| Principal — End-to-end TraceID | Root and child spans, propagated Go context, W3C HTTP trace context |
| Principal — Trace visualization and correlation | Grafana Tempo, Loki derived fields and trace-to-log navigation |
| Reproducibility | Versioned configuration, automated Go test and dashboard provisioning |
| Submission | Deployment instructions and 12 demonstration screenshots in this README |

The project targets the Principal (20-point) level in Kubernetes. The separate junior Docker Compose deployment is not part of this implementation. Final grading is determined by the assignment reviewer.

## References

- [OpenTelemetry](https://opentelemetry.io/) · [OpenTelemetry Operator](https://github.com/open-telemetry/opentelemetry-operator)
- [Prometheus](https://prometheus.io/) · [Fluent Bit](https://fluentbit.io/)
- [Grafana](https://grafana.com/) · [Loki](https://grafana.com/oss/loki/) · [Tempo](https://grafana.com/oss/tempo/)
- [FluxCD](https://fluxcd.io/) · [Flux GitHub bootstrap](https://fluxcd.io/flux/installation/bootstrap/github/)
- [ArgoCD](https://argo-cd.readthedocs.io/) · [Helm](https://helm.sh/) · [Terraform](https://developer.hashicorp.com/terraform)
- [Kubernetes](https://kubernetes.io/) · [Colima](https://github.com/abiosoft/colima)
- [W3C Trace Context](https://www.w3.org/TR/trace-context/)

## Author

**Stanislav Rudyi**

GitHub: [stan-rudyi](https://github.com/stan-rudyi)
