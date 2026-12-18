# Telegram Bot — Kubernetes, CI/CD & GitOps

A simple Telegram Bot written in Go using Cobra and Telebot v4.

The project demonstrates containerization, automated CI/CD pipelines, multi-platform Docker builds, and GitOps-based Kubernetes deployments using two different tools: **ArgoCD and FluxCD**.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Application development |
| Docker | Containerization |
| Docker Buildx | Multi-platform builds |
| GitHub Actions | CI/CD automation |
| GitHub Container Registry | Docker image storage |
| Kubernetes | Container orchestration |
| Helm | Application packaging |
| ArgoCD | GitOps continuous delivery |
| FluxCD | GitOps continuous delivery |
| Terraform | Infrastructure and FluxCD bootstrap |
| Colima | Local Kubernetes environment |

## Architecture

The project uses GitHub Actions to test, build, and publish Docker images. After a successful build, the Helm configuration is updated with the new image version.

GitOps controllers monitor the repository and synchronize the Kubernetes cluster with the desired configuration.

```mermaid
flowchart TD
    Dev[Developer] -->|Push to main| GH[GitHub Actions]

    GH --> Test[Go Tests]
    Test --> Build[Docker Buildx]
    Build -->|amd64 / arm64| GHCR[(GitHub Container Registry)]

    Build --> Update[Update Helm Image Tag]
    Update -->|Commit| Repo[(GitHub Repository)]

    Repo --> Argo[ArgoCD]
    Repo --> Flux[FluxCD]

    Argo --> K8s[Kubernetes]
    Flux --> K8s

    GHCR -->|Pull Image| K8s
    K8s --> Bot[Telegram Bot]
```

> ArgoCD and FluxCD are alternative GitOps deployment implementations. Use one controller to manage a given application release in a particular cluster.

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
│       ├── tgbot/
│       └── kustomization.yaml
├── helm/
│   ├── templates/
│   ├── Chart.yaml
│   └── values.yaml
├── terraform/
├── Dockerfile
├── Makefile
└── README.md
```

## Local Development

Run the application locally:

```bash
TELE_TOKEN=<token> go run . start
```

The bot uses long polling to receive Telegram updates.

**Important:** Only one replica may run per Telegram Bot Token. The Kubernetes Deployment uses `strategy: Recreate` to avoid running multiple instances simultaneously.

## Build & Test

Available Makefile commands:

```bash
make test
make build
make image
make version
```

- `make test` — runs Go vet and unit tests.
- `make build` — builds the application binary.
- `make image` — builds a Docker image.
- `make version` — displays the current application version.

## CI/CD Pipeline

The CI/CD pipeline is implemented using GitHub Actions and is triggered by pushes to the `main` branch.

### Continuous Integration

1. Checkout repository.
2. Configure Go environment.
3. Run application tests.
4. Determine application version.
5. Authenticate with GitHub Container Registry.
6. Configure QEMU and Docker Buildx.
7. Build and push multi-platform Docker images.

Supported architectures:

- `linux/amd64`
- `linux/arm64`

Images are published to:

```text
ghcr.io/stan-rudyi/tgbot
```

### Continuous Deployment

After a successful build:

1. Calculate the application version.
2. Update `image.tag` in `helm/values.yaml`.
3. Commit the updated Helm configuration.
4. Push the changes to the GitHub repository.

The automated commit uses `[skip ci]` to prevent unnecessary pipeline executions.

The GitOps controller detects the updated configuration and deploys the new application version.

---

# GitOps Deployment

This project provides two GitOps deployment approaches.

## Option 1 — ArgoCD

ArgoCD continuously monitors the Git repository and synchronizes Kubernetes resources with the desired state defined in Git.

### Prerequisites

- Kubernetes cluster.
- ArgoCD installed in the cluster.
- kubectl configured.
- Helm chart available in the repository.

### Configure Application Secret

Create the application namespace:

```bash
kubectl create namespace tgbot
```

Create the Telegram Bot Secret:

```bash
kubectl -n tgbot create secret generic tgbot-secret \
  --from-literal=TELE_TOKEN=<token>
```

### Deploy ArgoCD Application

Apply the ArgoCD Application manifest:

```bash
kubectl apply -f argocd/application.yaml
```

Check application resources:

```bash
kubectl get pods -n tgbot
kubectl get applications -n argocd
```

ArgoCD will monitor the repository and synchronize the application configuration.

> ArgoCD does not create the Telegram Bot Secret. It must exist before the first successful application deployment.

---

## Option 2 — FluxCD + Terraform

FluxCD provides a second GitOps implementation, with its bootstrap and repository synchronization configuration managed through Terraform.

The local Kubernetes environment uses Colima.

### Prerequisites

- Docker
- Colima
- kubectl
- Helm
- Flux CLI
- Terraform
- Git

### 1. Start Kubernetes

Start Colima with Kubernetes enabled:

```bash
colima start --kubernetes --cpu 2 --memory 4
```

Verify the cluster:

```bash
kubectl config current-context
kubectl get nodes
```

### 2. Bootstrap FluxCD with Terraform

Navigate to the Terraform directory:

```bash
cd terraform
```

Initialize Terraform:

```bash
terraform init
```

Review the execution plan:

```bash
terraform plan
```

Apply the configuration:

```bash
terraform apply
```

Terraform bootstraps FluxCD and configures synchronization with the GitHub repository.

### 3. Configure Telegram Bot Secret

Create the namespace:

```bash
kubectl create namespace tgbot \
  --dry-run=client -o yaml | kubectl apply -f -
```

Create the Secret:

```bash
read -s "TELE_TOKEN?Enter Telegram Bot Token: "

kubectl create secret generic tgbot-secret \
  --namespace tgbot \
  --from-literal=TELE_TOKEN="$TELE_TOKEN" \
  --dry-run=client -o yaml | kubectl apply -f -

unset TELE_TOKEN
```

The Secret is stored directly in Kubernetes and is not committed to Git.

### 4. Verify FluxCD Synchronization

Check all Flux resources:

```bash
flux get all -A
```

Manually trigger Git repository reconciliation:

```bash
flux reconcile source git flux-system \
  -n flux-system
```

Reconcile Kubernetes resources:

```bash
flux reconcile kustomization flux-system \
  -n flux-system \
  --with-source
```

### 5. Verify Application Deployment

```bash
kubectl get pods -n tgbot
kubectl get deployments -n tgbot
```

Check Helm releases:

```bash
flux get helmreleases -A
```

The application is managed through a FluxCD HelmRelease manifest located in:

```text
clusters/colima/tgbot/helmrelease.yaml
```

FluxCD automatically detects changes in Git and reconciles the Kubernetes cluster.

---

## Secrets Management

The Telegram Bot Token is stored as a Kubernetes Secret.

Security considerations:

- Never commit Telegram Bot Tokens to Git.
- Do not store Kubernetes Secret manifests containing plaintext credentials in the repository.
- Create application secrets separately from GitOps synchronization.
- Avoid exposing credentials in CI/CD logs.

## Monitoring & Troubleshooting

### Check Kubernetes Pods

```bash
kubectl get pods -n tgbot
```

### View Application Logs

```bash
kubectl logs -n tgbot deployment/tgbot
```

### Check Deployment Status

```bash
kubectl get deployment -n tgbot
```

### Check Helm Release

```bash
helm list -n tgbot
```

### Check FluxCD Resources

```bash
flux get all -A
```

### Check FluxCD Controllers

```bash
kubectl get pods -n flux-system
```

## Key Features

- Go-based Telegram Bot.
- Automated CI/CD with GitHub Actions.
- Multi-architecture Docker builds.
- Docker image publishing to GHCR.
- Automated Helm version updates.
- Kubernetes deployment using Helm.
- GitOps with ArgoCD.
- GitOps with FluxCD.
- Terraform-managed FluxCD bootstrap.
- Kubernetes Secret-based application configuration.
- Container security hardening.

## Author

**Stanislav Rudyi**

GitHub: https://github.com/stan-rudyi