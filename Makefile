SHELL := /bin/bash
BIN := $(CURDIR)/.local/bin
COMPOSE := docker compose --env-file .env -f deploy/compose.yaml
.PHONY: bootstrap infra deps migrate seed sample dev stop build test check smoke e2e tools generate

bootstrap: infra deps seed sample
	@echo 'Ready. Run make dev. Local accounts: admin / listener; passwords are in .env.'
infra:
	sh deploy/init.sh
deps:
	cd web && pnpm install --frozen-lockfile
	cd server && go mod download
migrate seed: infra
	@set -a; source .env; set +a; cd server && go run ./cmd/setup $(if $(filter seed,$@),-seed)
sample:
	python3 deploy/sample.py
.local/bin/api .local/bin/worker: server/go.mod server/go.sum $(shell find server -name '*.go')
	mkdir -p .local/bin
	cd server && go build -o ../$@ ./cmd/$(@F)
dev: .local/bin/api .local/bin/worker
	bash deploy/dev.sh
stop:
	$(COMPOSE) stop
build: .local/bin/api .local/bin/worker
	cd web && pnpm build
test:
	cd server && go vet ./... && go test -race ./...
	cd web && pnpm lint && pnpm test
check: test build
smoke: sample
	@set -a; source .env; set +a; python3 deploy/check.py
	@set -a; source .env; set +a; cd server && JM_LOCAL_TEST=1 go test -count=1 ./internal/modules/identity ./internal/modules/library ./internal/modules/community
e2e: sample
	@source .env; export ADMIN_PASSWORD AUDITOR_PASSWORD LISTENER_PASSWORD SECOND_PASSWORD; cd web && pnpm e2e
tools:
	GOBIN='$(BIN)' go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.5.1
	GOBIN='$(BIN)' go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
generate:
	.local/bin/oapi-codegen -generate types,gin -package transport -o server/internal/transport/api.gen.go contracts/openapi.yaml
	cd server && ../.local/bin/sqlc generate
	cd web && pnpm generate
