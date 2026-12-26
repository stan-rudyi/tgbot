.PHONY: all format test build image push version helm-package helm-push clean

all: image push

APP          := tgbot
PROJECT      := cloud-native-devops
MODULE       := $(shell go list -m)
REGISTRY     ?= ghcr.io
REPOSITORY   ?= stan-rudyi
HELM_VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo v0.0.0)
VERSION      ?= $(HELM_VERSION)-$(shell git rev-parse --short=7 HEAD)
TARGETOS     ?= linux
TARGETARCH   ?= amd64
IMAGE        := $(REGISTRY)/$(REPOSITORY)/$(PROJECT):$(VERSION)

# Print the version (used by CI so tag logic lives in one place)
version:
	@echo $(VERSION)

format:
	gofmt -s -w ./

test:
	go vet ./...
	go test -v ./...

build: format
	CGO_ENABLED=0 GOOS=$(TARGETOS) GOARCH=$(TARGETARCH) go build -v -o $(APP) \
	  -ldflags "-s -w -X $(MODULE)/cmd.appVersion=$(VERSION)"

image:
	docker build --platform $(TARGETOS)/$(TARGETARCH) . -t $(IMAGE) \
	  --build-arg TARGETOS=$(TARGETOS) \
	  --build-arg TARGETARCH=$(TARGETARCH) \
	  --build-arg VERSION=$(VERSION)

push:
	docker push $(IMAGE)

helm-package:
	helm package helm/ --version $(HELM_VERSION:v%=%) --app-version $(VERSION)

helm-push:
	helm push $(APP)-$(HELM_VERSION:v%=%).tgz oci://$(REGISTRY)/$(REPOSITORY)/charts

clean:
	rm -f $(APP) $(APP)-*.tgz
