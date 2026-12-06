.PHONY: dev test vet types-check check build \
        local-tools local-fetch-manifests local-up local-sync local-seed-secrets local-monitoring-roles local-smoke local-e2e local-down local-oidc local-emulators local-status \
        sample-images

# --- platform-control (Laravel for Go + Inertia + React) ---

dev:
	cd platform-control && npm run dev

test:
	cd platform-control && go test ./...

vet:
	cd platform-control && go vet ./...

types-check:
	cd platform-control && npm run types:check

check:
	cd platform-control && npm run check

build:
	cd platform-control && npm run build && go build -o app .

# --- Local test environment (Podman Compose + kind + Flux + Gateway API + Knative + KEDA + ESO) ---

local-tools:
	./scripts/install-local-tools.sh

local-fetch-manifests:
	./scripts/fetch-knative-manifests.sh

local-up:
	./scripts/local-up.sh

local-sync:
	./scripts/local-seed-git.sh

local-seed-secrets:
	./scripts/local-seed-secrets.sh

local-monitoring-roles:
	./scripts/ensure-monitoring-roles.sh

local-smoke:
	./scripts/local-smoke.sh

local-e2e:
	./scripts/local-e2e.sh $(ARGS)

local-down:
	./scripts/local-down.sh

local-oidc:
	podman network exists kind || podman network create kind
	podman-compose --profile oidc up -d keycloak

local-emulators:
	podman network exists kind || podman network create kind
	podman-compose --profile emulators up -d pubsub

local-status:
	@echo "=== Compose containers ==="
	podman ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
	@echo ""
	@echo "=== Flux Sources & Kustomizations ==="
	flux --context kind-dev-platform get sources git -A || true
	flux --context kind-dev-platform get kustomizations -A || true
	@echo ""
	@echo "=== Knative Services ==="
	kubectl --context kind-dev-platform get ksvc -A || true

# --- Sample application images (pushed to the local OCI registry) ---

sample-images:
	./scripts/build-sample-apps.sh
