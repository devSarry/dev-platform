# Sample Applications (`Phase 1`)

Each subdirectory here is a standalone tenant application repository. They contain only application code: the platform generates Kubernetes manifests and GitOps resources into a separate tenant deploy repo, so no `platform.yaml`, Docker/Kubernetes manifests, or other platform files live here. (A `platform.yaml` in a tenant repo is an optional export produced by the platform, never a required input.)

- `payments-api/` — Minimal .NET 10 API published as Native AOT (fast cold start) with health endpoint, CloudEvent ingestion for Knative handlers, and `--migrate` / `--report` CLI modes for pre-deploy and JobSink jobs.
- `hello-django/` — Minimal Django 5.2 app (precompiled bytecode, preloaded gunicorn) with health endpoint, CloudEvent ingestion, `migrate`, and a `report` management command.

Both apps are configured entirely through environment variables:

| Variable | Used by | Default |
| --- | --- | --- |
| `PORT` | both | `8080` |
| `PLATFORM_TENANT` | both | `local` |
| `PLATFORM_ENV` | both | `local` |
| `GREETING` | both | `hello` |
| `DATABASE_URL` | Django | unset (SQLite in `/tmp`) |
| `DJANGO_ALLOWED_HOSTS` | Django | `*` |
| `DJANGO_SECRET_KEY` | Django | insecure development key |
| `LOG_LEVEL` | Django | `INFO` |

Routes:

- `GET /healthz` → `200 {"status":"ok"}`
- `GET /` → `{"app":..., "tenant":..., "env":..., "message":...}`
- `POST /events` → accepts binary or structured mode CloudEvents, logs `ce-type` / `ce-id`, returns `202`

## Building images

`scripts/build-sample-apps.sh` builds both images with Podman, pushes them to the local registry (`localhost:5001`), and prints the registry-served digests:

```sh
./scripts/build-sample-apps.sh
# or: make sample-images
```

The final block is machine-readable and is what the platform uses when rendering manifests:

```
payments-api=localhost:5001/sample/payments-api@sha256:...
hello-django=localhost:5001/sample/hello-django@sha256:...
```

The .NET app requires `mcr.microsoft.com/dotnet/sdk:10.0` for the build and has no host SDK dependency; the Django app builds on `python:3.13-slim`.
