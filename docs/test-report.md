# Test report: developer platform, local build (Dec 6, 2026)

This report is for the product owner to review. Work through it top to bottom, tick each test case, and note feedback in the **Your feedback** lines. Every feature here is merged on `main` and runs on the local stack: kind on Podman, Compose services, and the control plane at http://localhost:8000.

Screenshots from the verification runs are in [`docs/test-report/`](test-report/).

---

## 0. Before you start

### Start everything
| Situation | Commands |
| --- | --- |
| Stack already running (the normal case today) | `make local-status`. The control plane is already running on http://localhost:8000 from a build of `main`. If you prefer hot reload, stop it with `pkill -x pc-main` and run `make dev` instead. |
| After a reboot | `make local-up`, then `make local-sync`, then `cd platform-control && go run . migrate && go run . platform:sync`, then `make dev` |
| Fresh data | `cd platform-control && go run . migrate:fresh --seed && go run . platform:sync`. This wipes the portal DB. Seeded envs come back without deployments. |

### Useful URLs
| What | URL |
| --- | --- |
| Portal | http://localhost:8000 |
| Forgejo (Git, holds the tenant deploy repos) | http://127.0.0.1:3000 (`platform-bot` / `platform-local-dev-pass`) |
| Mailpit (all email) | http://127.0.0.1:8025 |
| Webhook catcher (stands in for Slack) | `podman logs -f dev-platform-webhook-catcher` |
| Prometheus / Alertmanager | http://prometheus.127.0.0.1.sslip.io:8080 / http://alertmanager.127.0.0.1.sslip.io:8080 |
| App URLs | `http://<app>.<tenant>-<app>-<env>.127.0.0.1.sslip.io:8080` |

### Who to sign in as (user switcher on `/login`)
| Identity | Roles | Use it to check |
| --- | --- | --- |
| **Alice** | platform admin; owner of `payments` and `sandbox` | everything an owner or admin can do |
| **Bob** | developer in both tenants | deploys, settings, secrets, commands in non-prod; no app/env/resource creation |
| **Carol** | developer + prod-deployer | prod-specific rules |
| **Dan** | viewer | read-only everywhere |
| **Eve** | none | gets 403 on every tenant |

Keycloak sign-in instead of the switcher: set `IDENTITY_PROVIDER=oidc` in `platform-control/.env`, run `make local-oidc`, and sign in as alice…eve with password `password`.

### Automated verification already run on the merged `main`
| Check | Result |
| --- | --- |
| `go test ./...` (13 packages: renderer golden files, adapters, feature tests) | all pass |
| `npm run types:check`, `npm run check`, `npm run build` | pass |
| `make local-e2e`: create app → settings → env → deploy as Bob → ready → gateway request → Eve/Dan 403 → scale to zero → cleanup | **9/9**, cold start 1212 ms |
| `scripts/local-smoke.sh`: Flux, ESO, Knative, gateway, monitoring, scale to zero | pass (cold start 757 ms) |
| Orchestrator review run (`review_flows.py`): wave 2 and 3 features together on main | **26/26**: deploy → attach DB + cache → app reaches both → `migrate` command against the DB → compute preset applied → DB health rules listed → all pages 200 → cleanup |

---

## 1. Sign-in, identities and permissions (Phase 3)
**Where:** `/login`, the avatar menu at top right.

| # | Steps | Expected |
| --- | --- | --- |
| 1.1 | Open http://localhost:8000 while signed out | Redirect to `/login` with a switcher listing Alice…Eve and their groups |
| 1.2 | Sign in as Bob, then sign out from the avatar menu | Bob lands on the tenant grid (he is in two tenants); sign-out returns to `/login` |
| 1.3 | Sign in as Eve, open `/tenants/payments` | Dashboard says she's not a member; the tenant page returns 403 |
| 1.4 | *(optional)* Keycloak sign-in as above | Same tenants and roles as the static identity |

**Evidence:** feature tests in `auth_test.go` and `tenants_test.go`; e2e step "Authorization checks"; a real Keycloak login was scripted during task G.
**Your feedback:** ______

## 2. Tenants: Overview, Applications, Resources, Network, Usage, Settings
**Where:** click a tenant. Single-tenant users land here directly. Screenshot: `test-report/t1-overview.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 2.1 | Alice → Payments Team → **Overview** | Header with "Search environments" and a black "+ New application" button. Environments table showing app · env, URL, **Requests (10h)** with error % and sparkline, and latest deployment. Alerts and Active previews panels below. |
| 2.2 | Send some traffic: `for i in $(seq 50); do curl -s -o /dev/null -H "Host: payments-api.payments-payments-api-dev.127.0.0.1.sslip.io" http://127.0.0.1:8080/; done`, then reload | Request count goes up |
| 2.3 | Tabs **Applications / Resources / Network / Usage** | App cards; attached resources; env domains; Usage shows an empty state (Phase 9) |
| 2.4 | **Settings** → General / Notifications / Alerts / Members / Audit log | Owners can edit the name and description. Members maps roles → groups → users. The audit log lists every action. |
| 2.5 | As Alice on the dashboard: **+ New tenant** `demo` | Tenant, `platform/demo-deploy` repo in Forgejo, and `tenant-demo` Flux object created. Alice can view it (admin) but has no role there, because membership comes from Saviynt-governed groups. |

**Your feedback:** ______

## 3. Applications, app settings and manifest preview (Phases 2–3)
**Where:** tenant → Applications → app → tabs **Environments / Settings / Manifests**.

| # | Steps | Expected |
| --- | --- | --- |
| 3.1 | Alice → Sandbox → + New application: `demo`, Python | App created with a default `web` process (8080, `/healthz`) |
| 3.2 | Settings: add a `handler` with cron `*/5 * * * *` and a `job` with pre-deploy, add env var `DJANGO_ALLOWED_HOSTS=*`, then save | Saved; settings version goes up |
| 3.3 | Try a handler with no trigger | Inline validation error; nothing saved |
| 3.4 | **Manifests** tab | File tree of the exact YAML that goes to Git: Knative Service, PingSource, pre-deploy Job, and the Flux chain infra → predeploy → app |
| 3.5 | As Bob: try to create an app | 403. Bob *can* edit settings. |

**Your feedback:** ______

## 4. Environments and GitOps (Phase 3)
**Where:** app → Environments → + New environment.

| # | Steps | Expected |
| --- | --- | --- |
| 4.1 | Create `dev`, `staging` and `pr-1` | Tier and deploy-trigger defaults: dev = auto, staging = CI-gated, pr-1 = preview |
| 4.2 | Open Forgejo `platform/sandbox-deploy` | A commit by Platform Bot with `apps/demo/envs/<env>/infra/…` and `clusters/local/…` |
| 4.3 | `flux --context kind-dev-platform get ks -A \| grep demo` | `sandbox-demo-dev-infra` Ready, and namespace `sandbox-demo-dev` with RoleBindings, quota, LimitRange and NetworkPolicy |
| 4.4 | In Forgejo, edit `apps/demo/components/overrides/kustomization.yaml`, then change a setting in the portal | Your edit survives the platform's next commit |

**Your feedback:** ______

## 5. Deploying, status and scale to zero (Phases 1, 3, 5-partial)
**Where:** environment → **Environment** tab (canvas) and **Deployments**. Screenshot: `test-report/env-live.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 5.1 | As Bob: Deploy → image `localhost:5001/sample/hello-django:r3res1` | Status goes Provisioning → **Ready** within about 1 minute. The canvas shows the cloud-domain URL and revision; Latest deployments shows "Deployed from main … by Bob Developer". |
| 5.2 | Open the URL (curl with the Host header, or the sslip URL on port 8080) | JSON from the app |
| 5.3 | Wait about 60–90 s without traffic, then call again | Pod scales to 0; first request ≈ 0.7–1.2 s |
| 5.4 | Deploy twice quickly | The older pending deployment is marked superseded |
| 5.5 | Change an app setting after deploying | "Settings changed since this deployment" notice; applied on the next deploy |
| 5.6 | Try deploying to an env named `prod` | Refused: prod is deployed by promotion (Phase 5, not built yet) |

**Measured:** first request after scale to zero is 680–1212 ms (target < 3 s); deploy → live ≈ 40–65 s.
**Your feedback:** ______

## 6. Environment variables and secrets (Phase 4)
**Where:** environment → **Settings → Variables**. Screenshots: `test-report/r1-variables.png`, `r1-set-value-sheet.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 6.1 | Add a plain env var and save | Applied on the next deploy |
| 6.2 | **+ Add secret** `GREETING` with a value | Value written to the secret store (locally a Kubernetes Secret in `platform-secret-store`, standing in for Secret Manager). Row shows "Set · updated … by …". A new revision rolls immediately. |
| 6.3 | `curl` the hello-django app | `"message"` shows the secret value |
| 6.4 | Rotate → new value | New revision in about 40 s; response changes |
| 6.5 | Check the deploy repo in Forgejo | Only names, `force-sync` and the `secrets-generation` annotation; **no values** |
| 6.6 | As Dan: try to set a secret | 403 |

**Security note:** during review I found that a form that failed validation stored the submitted secret value in the session, which lives in Postgres. Fixed with `DontFlash` plus a regression test.
**Your feedback:** ______

## 7. Resources: database, cache, bucket, email (Phase 4)
**Where:** environment canvas → **Add resource** (owners only). Screenshots: `test-report/r3-menu.png`, `r3-canvas.png`, `r3-sheet.png`, `r3-tenant-resources.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 7.1 | As Alice on a deployed env: Add resource → Database, then Cache, Bucket and Email | Dark menu; each card goes Provisioning → **Ready**; the app rolls |
| 7.2 | `curl -H "Host: …" http://127.0.0.1:8080/resources` (hello-django `r3res1` image) | `{"database":"ok","cache":"ok","bucket":"ok","email":"ok"}`. The test mail appears in Mailpit. |
| 7.3 | Click the Database card | Sheet with tabs Overview (connection facts plus injected variable *names*), Credentials (Rotate) and Danger zone (Detach) |
| 7.4 | Rotate the database credentials | New revision; app still ok; the old password no longer works |
| 7.5 | Detach Cache | `/resources` shows cache "not configured"; the Valkey ACL user is removed |
| 7.6 | Try deleting the env while resources are attached | Refused: "Detach this environment's resources first" |
| 7.7 | As Bob: Add resource | Not shown; API returns 403 |

**Isolation:** each environment gets its own Postgres role and database, and its own Valkey ACL user restricted to `<namespace>:*` keys. Locally the bucket is isolated by name only, because fake-gcs has no auth; on GCP, IAM provides the boundary.
**Your feedback:** ______

## 8. App cluster settings (Laravel Cloud drawer)
**Where:** environment canvas → click **App cluster** (or another process card). Screenshots: `test-report/c1-sheet-general.png`, `c1-sheet-autoscaling.png`, `c1-sheet-advanced.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 8.1 | General → Compute `Flex 512 MiB · 0.5 vCPU` → Update | Pod requests 500m / 512Mi; footer cost "up to $X/mo" |
| 8.2 | Scale to zero → Sleep after 1 minute | Pod stays about 2 min after the last request (60 s window + 1 min retention), then 0 |
| 8.3 | Wake-up interval 2 min | Keep-warm PingSource; a pod appears about every 2 min |
| 8.4 | Scheduler off | Cron-triggered handlers and jobs are not deployed in this env |
| 8.5 | Autoscaling min/max/target; Advanced command, port and health check | Applied; prod rejects min 0 |
| 8.6 | + New process (worker / handler) | Added to the app settings with validation |

Changes roll out immediately. That differs from app settings, which wait for the next deploy. Tell me if you'd rather stage these too.
**Your feedback:** ______

## 9. Commands (one-off commands)
**Where:** environment → **Commands** tab. Screenshots: `test-report/x1-commands.png`, `x1-command-output.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 9.1 | On a deployed Django env: run `python manage.py migrate` | Timeline queued → committed → running → finished (about 30–60 s), exit 0, output shown |
| 9.2 | Run `python manage.py nosuchcommand` | Exit 1, error output shown |
| 9.3 | Look in the deploy repo under `apps/<app>/envs/<env>/commands/` | The Job manifest (image by digest, args, no shell) |
| 9.4 | As Dan | Run is refused (403) |

**Design note:** commands are rendered into Git and Flux applies them, which keeps the platform GitOps-pure. The cost is about 30–60 s of start-up latency. Output is available while the Job's pod exists (up to 1 h).
**Your feedback:** ______

## 10. Monitoring: logs and metrics
**Where:** environment → **Monitoring** → Overview / Requests / Metrics / Logs / Alerts. Screenshots: `test-report/m1-overview.png`, `m1-requests.png`, `m1-metrics.png`, `m1-logs.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 10.1 | Generate traffic (as in 2.2, including a path that returns 404) | Overview shows request rate, errors (5xx %), p50/p95 latency and instances; Instances shows scale to zero as a step chart |
| 10.2 | Requests | By status class and by revision |
| 10.3 | Metrics | CPU and memory per process, with request/limit as dashed lines |
| 10.4 | Logs → toggle **Live**, then search, filter by level or process, Download | Multi-line .NET and Python entries folded; timestamps per entry; no duplicates while live |
| 10.5 | A new env before its first deploy | "Deploy to start monitoring" empty state |

**Limits:** logs come from live pods, so after scale to zero older logs are gone until the Cloud Logging adapter exists. Requests in the first scrape interval after a cold start are under-counted.
**Your feedback:** ______

## 11. Alerts and notifications (Phase 6)
**Where:** tenant **Settings → Notifications** and **Settings → Alerts**; the tenant Overview Alerts panel; env **Monitoring → Alerts**. Screenshots: `test-report/a1-notifications.png`, `a1-alerts.png`, `a1-overview.png`, `a1-monitoring-alerts.png`.

| # | Steps | Expected |
| --- | --- | --- |
| 11.1 | Settings → Notifications → + Add channel: **Slack** with webhook `http://webhook-catcher:8080/slack-test`; **Email** to `team@dev.local`, with categories on → **Send test** | Message in the webhook catcher log and in Mailpit. The webhook URL is shown as "Webhook ••••". |
| 11.2 | Settings → Alerts | Default rules per env (crash loop, 5xx, p95, CPU, memory, plus database/cache health while attached). Edit a threshold, mute for 1 h, add a custom PromQL rule (invalid PromQL is rejected). |
| 11.3 | Crash test: on a throwaway app, set the web process command to `python -m nosuchmodule` and deploy | **Crash loop** alert within about 5 min (measured 4m34s) to Slack and email, shown on the tenant Overview Alerts panel and in Monitoring → Alerts. A **deployment failed** platform notification follows when the status collector gives up on the revision (measured about 6 min after deploy). |
| 11.4 | Attach and detach a database | "Database attached/detached to app · env" notifications (resource-changes category) |
| 11.5 | As Bob: edit a dev rule (allowed); edit a prod rule (refused) | Owner/developer for non-prod; owner only for prod |

Under the hood: `PrometheusRule` + `AlertmanagerConfig` are committed to the deploy repo. On GCP, the same PromQL renders to Cloud Monitoring alert policies through Config Connector; that path is tested with golden files only.
**Your feedback:** ______

---

## 12. Not built yet
| Area | Status |
| --- | --- |
| Edge network drawer (cache, response rules, firewall) and **custom domains** | Next wave (E1) |
| Create-application wizard (import repo / use template, framework detection), **deploy hook + API tokens**, CI integration panel, local CI | Wave 4 (O1, O2). Team CI builds images. |
| CI-gated / auto deploy triggers, promotion to prod, pre-deploy jobs actually gating a deploy, outbound deployment webhooks | Phase 5 |
| Preview environments (Flux Operator ResourceSets on labelled PRs) | Phase 7 |
| Usage, metering, budgets; Saviynt access report; prod cluster | Phase 9 |
| GCP adapters with real calls (Secret Manager, Artifact Registry, Cloud Logging, GitHub/ADO host) | Ports exist; local adapters only. Config Connector YAML for resources and alerts is rendered and golden-tested. |
| GCP sandbox (Terraform, GKE, WIF) | Phase 0B, not started |

## 13. Defaults I assumed (please confirm or change)
1. Control plane in Go (Laravel for Go); Forgejo stands in for the Git host behind `gitops.Host`.
2. `plat-platform-admin` creates tenants and sees all tenants read-only. Creating a tenant grants no role.
    a. this is correct. platform admins create tenants. it should provision a gcp project for the tenant.
    b. one of the key things to setup is a cloud sql db the first db will act as a shared db. by default apps will add databases into the 
    shared instance unless they decide to create a dedicated intance for the app.
    c. The databases create will also need to use cloud sql proxy and iam authentication. I will provide example of this later when we get here.
3. Cluster settings and secrets apply **immediately**; app settings and env vars apply on the **next deploy**.
    a. We should be using stakater/reloader so if secrets get updated the deploymnent/service should reload. Show a toast to remind users of the behavior.
    b. secrets need to generate a gcp secret. and the through the UI you should be able to add new values.
4. Commands go through Git and Flux (30–60 s latency) instead of a direct API call.
5. Compute presets and prices: flex-256, flex-512, flex-1g, pro-2g at $8 per vCPU-month and $2 per GiB-month. These are placeholders; send real numbers.
6. Muted alert rules are left out of the rendered rules rather than silenced in Alertmanager.
7. On GCP, Slack alerts go through a webhook channel (`ALERTS_SLACK_RELAY_URL`), because Cloud Monitoring's native Slack channel needs an OAuth app. Im not 100% sure we need to route everything through GCP Clopud monitoring. It adds additional costs and complexity. Instead tight integration with GCP is key meaining deep links to gcp log explorer and alert manager.
8. Local kube-proxy runs in nftables mode (the iptables mode broke once there were many Knative Services).

## 14. Questions for you
1. Which **Git host** for production: GitHub, Azure DevOps or GitLab? This decides the next `gitops.Host` adapter and how the deploy hook and PR flows work.
Github is the target.
2. **Production SMTP relay** for email resources and notifications? so alerts should be configured via gcp alerts (I think. Im not sure how possible this is.) If this is not possible we will use some mail api like mailchimp.
3. Should cluster-settings changes be **staged until the next deploy** (like app settings) or stay immediate?
    a. They should be immediate with a default warning in prod. Also cluster setting changes should prompt and ask if they want them copied to the other envs.
4. What should **Usage** show first: compute hours, database size, requests? This one is tricky since its in a kubernetes cluster and in our gcp env we get CUDs discounts and they must be calculated. But if the APP is able to somehow query the gcp apis for billing info it should show the itemized costs of each resource. Compute hours, DB Costs, Bucket, 
5. What is the "2/6" indicator in Laravel Cloud's top bar, and do you want it?
 The 2/6 is an onboarding/tutorial widget to help setup the environment. We can leave that out for now.
6. Next priority: **E1** (edge network + domains) and **O1/O2** (repo onboarding + deploy hook), or something from this review first?
