# Sample Applications (`Phase 1`)

Each subdirectory here represents a standalone tenant application repository containing application code plus `platform.yaml`:

- `dotnet-api/` — Minimal .NET API (ReadyToRun / Native AOT) with health endpoint, queue worker, and `platform.yaml`
- `django-app/` — Minimal Django app (precompiled bytecode, preloaded gunicorn) with health endpoint and `platform.yaml`
