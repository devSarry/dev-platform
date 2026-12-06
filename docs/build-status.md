# Build status board

Live tracker for the multi-agent build. The orchestrator (Opus 5.5) splits the plan into tasks, implementation agents (DeepSeek V4.1 Flash 1017 via OpenRouter) do the coding, and the orchestrator reviews, re-runs the checks, and commits each accepted task.

Watch an agent live in a second terminal: `opencode -s <session-id>` (or from the parent session press `Down` for the subagent picker).

## Tasks

| # | Task | Phase | Agent session | Status | Review | Commit |
| --- | --- | --- | --- | --- | --- | --- |
| A | Manifest renderer + JSON Schema + `platform:render` | 2 | `ses_db7879634ffeQCbC9aTvoMYRyx` | done | golden + kustomize tests re-run, output inspected | `0adafb6` |
| A2 | Renderer: infra → predeploy → app Flux chain | 2 | `ses_db7879634ffeQCbC9aTvoMYRyx` | done | dependsOn chain inspected, tests re-run | `934b9f9` |
| B1 | Postgres + domain model (tenants, apps, envs, groups, audit) | 3 | `ses_db7873e59ffek6mbO7PRLdnLUQ` | done | vet + tests re-run, code reviewed | `7df7c95` |
| B2 | Identity port, dev sign-in, portal shell | 3 | `ses_db773ca53ffeJTLfrUpnQi1BQn` | done | tests re-run; live server: login → dashboard → tenant, 404 | `2813616` |
| — | Unify app settings on `renderer.AppSettings` | 2/3 | orchestrator | done | tests re-run, reseeded | `f9295a7` |
| C | .NET 10 AOT + Django sample apps, image build script | 1 | `ses_db786f594ffe0QUgONlb2mTDXB` | done | images in registry, digests verified | `45f2d96` |
| D | Laravel Cloud-style portal + tenant/app/settings/env CRUD, manifest preview, members, audit | 3 | `ses_db7657eb4ffelJLqf90KKrNoGa` | done | tests + lint re-run, screenshot compared to reference, no hard-coded local values outside config | `f3cd977` |
| E | GitOps writer behind `gitops.Host` port: tenant deploy repos, platform-tenants Flux wiring, sync jobs | 3 | `ses_db76503a1ffe6C02q3ZIvgdZY4` | done | tests re-run; Flux shows tenant-payments, tenant-sandbox, payments-payments-api-dev-infra Ready; namespace + RBAC + quota exist; smoke passes; re-sync is a no-op | `a92ded9` |
| F | Deployments (manual deploy by digest) + Flux/Knative status collector | 3/5 | `ses_db7306795ffeU4DlDvs7DIT9Ug` | done | tests re-run; both sample apps live via gateway (my curl: 0.73s / 1.0s cold); env rows ready, deployments live; screenshot checked | `2731e31` |
| F2 | LimitRange + restore memory quota; single platform settings via services | 3 | `ses_db7306795ffeU4DlDvs7DIT9Ug` | done | tests re-run; quota counts queue-proxy usage; both apps 200 | `293f177` |
| — | Platform admins view every tenant (gap found by H) | 3 | orchestrator | done | new test + suite green | `364cc91` |
| G | OIDC sign-in adapter (Keycloak locally, Entra-ready) | 3 | `ses_db74a6575ffe5zV47IC1G1VZ8D` | done | tests re-run; code reviewed (PKCE, JWKS, nonce/state constant-time); agent did a real Keycloak login as alice | `5f651de` |
| H | `make local-e2e` script + `docs/local-demo.md` feature checklist | 3 | `ses_db695ff46ffe5E05Qmnlf6hix4` | done | orchestrator ran e2e 3×: all steps pass except scale-to-zero for brand-new namespaces (real bug, see I) | `8eaaac2` |
| I | Investigate: apps in new namespaces never scale to zero (autoscaler→activator probe times out) | 1/3 | `ses_db66474d3ffe74B5JRMLCzojSt` | running | | |

## Defaults assumed (flag for review)

- Control plane language: Go (Laravel for Go), as already scaffolded in the repo.
- Local Git host: Forgejo (Gitea-compatible API). The production Git host is still an open question.
- Portal UI follows the Laravel Cloud dashboard look: top bar with tenant / app · env switchers, tab bar, environment canvas with grouped resource cards and status dots, "Latest deployments" list.
- Platform admin group `plat-platform-admin` may create tenants (locally: dev-alice).
- Pub/Sub → Eventing bridge: renderer emits Triggers filtered on the Pub/Sub event type; ingestion choice is still to be measured in Phase 1.
