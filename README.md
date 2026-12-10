# tgbot

Simple Telegram bot in Go (cobra + telebot v4), deployed to Kubernetes via Helm + ArgoCD.

## Run locally

```bash
TELE_TOKEN=<token> go run . start
```

## Build & test

```bash
make test          # go vet + go test
make build         # local binary
make image         # docker image (tag: <git-tag>-<sha7>-linux-amd64)
make version       # print the current version
```

## Deploy

```bash
kubectl create secret generic tgbot-secret --from-literal=TELE_TOKEN=<token>
helm upgrade --install tgbot ./helm
```

### ArgoCD

```bash
kubectl create namespace tgbot
kubectl -n tgbot create secret generic tgbot-secret --from-literal=TELE_TOKEN=<token>
kubectl apply -f argocd/application.yaml
```

ArgoCD does not create the Secret, so create it before the first sync.

> The bot uses long polling, so only **one** replica may run per token
> (the Deployment uses `strategy: Recreate`).

## Pipeline

```mermaid
flowchart LR
  Dev[Developer] -->|push develop| GH[GitHub Actions]
  GH --> T[make test]
  T --> B[make image]
  B -->|push| R[(ghcr.io)]
  GH --> U[Update image.tag in helm/values.yaml]
  U -->|commit| Repo[(Git repo)]
  Repo -->|watch| Argo[ArgoCD]
  R -->|pull image| K8s[Kubernetes]
  Argo -->|sync| K8s
  K8s --> Bot[Telegram bot]
```
