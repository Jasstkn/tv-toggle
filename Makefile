-include .env

TARGET_OS ?= $(shell go env GOHOSTOS)
TARGET_ARCH ?= $(shell go env GOHOSTARCH)
BIN := build/$(TARGET_OS)-$(TARGET_ARCH)/tv-toggle$(if $(filter windows,$(TARGET_OS)),.exe)
.PHONY: build run test fmt fmt-check lint vuln check clean

build:
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) CGO_ENABLED=0 go build -trimpath -o "$(BIN)" .

run: export TV_TOKEN := $(TV_TOKEN)
run: export TV_MAC := $(TV_MAC)
run: export TV_BROADCAST := $(TV_BROADCAST)
run:
	@test -n "$(TV_IP)" || { echo 'Set TV_IP in .env'; exit 1; }
	go run . serve "$(TV_IP)"

test:
	go test -race ./...

fmt:
	go fmt ./...

fmt-check:
	@files=$$(gofmt -l .) || exit 1; \
	  if [ -n "$$files" ]; then echo "$$files"; echo "Run make fmt"; exit 1; fi

lint:
	golangci-lint run ./...

vuln:
	GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) CGO_ENABLED=0 govulncheck ./...

check: fmt-check lint test vuln

clean:
	rm -f build/*/tv-toggle build/*/tv-toggle.exe

SPOT_ARGS ?= --ssh-agent
.PHONY: plan deploy
plan deploy:
	@test -n "$(PI_HOST)" && test -n "$(PI_USER)" || { echo 'Set PI_HOST and PI_USER in .env'; exit 1; }
	@test "$(TARGET_OS)" = linux || { echo 'Deployment requires a Linux build'; exit 1; }
	@test -f "$(BIN)" || { echo 'Missing $(BIN). Run make build for this target first.'; exit 1; }
	spot -p spot.yml -n deploy -t "$(PI_HOST)" -u "$(PI_USER)" $(SPOT_ARGS) \
	  --known-hosts "$(HOME)/.ssh/known_hosts" $(if $(filter plan,$@),--local --dry -v) \
	  -e ARTIFACT:"$(BIN)" -e LOGIN:"$(PI_USER)" -e RUN_ID:$$$$ -e ARCH:$(TARGET_ARCH)
