FROM golang:1.27 AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
      -ldflags "-s -w -X github.com/stan-rudyi/cloud-native-devops/cmd.appVersion=${VERSION}" \
      -o /tgbot .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /tgbot /tgbot
USER nonroot:nonroot
ENTRYPOINT ["/tgbot", "start"]
