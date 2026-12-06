# How to run and test the platform locally
> **Update Dec 6:** the tenant tabs, resources, monitoring, alerts, commands and cluster settings changed after this guide was written. Use [`docs/test-report.md`](test-report.md) as the current walkthrough.

This guide is for trying the platform by hand in a browser. Everything runs on
your machine: Podman Compose provides Postgres, Forgejo, the image registry and
friends; a `kind` cluster runs Flux, Knative, Envoy Gateway and External Secrets;
the control plane is a Go process on port 8000.

If you only want to know whether the whole path works, run the automated
end-to-end check first:

```shell
make local-e2e          # creates a throwaway app, deploys, checks, cleans up (~6 min)
make local-e2e ARGS=--keep   # leave the app in the portal for poking around
```

The rest of this document explains what to click and what you should see.

## Start everything

### First-time setup

Run from the repository root unless a step says otherwise.

```shell
make local-tools        # installs kubectl, kind, helm, flux, kustomize if missing
make local-up           # Compose services, kind cluster, Flux, Knative, ESO, seed repos
make local-sync         # seeds the Forgejo repos platform-infra, sandbox-deploy, platform-tenants
make sample-images      # builds and pushes sample/hello-django and sample/payments-api

cd platform-control
npm install
go run . migrate:fresh --seed
go run . platform:sync
```

`make local-up` is idempotent: it is also the command you run on later days
when the cluster is not running.

The seed creates two tenants (`payments`, `sandbox`) and two applications
(`payments-api` in `payments`, `hello-django` in `sandbox`), each with a `dev`
environment. There are no deployments yet, so the environments start in
`pending`.

### Daily start

```shell
make local-up   # only if the kind cluster or Compose services were stopped
make dev
```

`make dev` starts four processes in one terminal: the control plane (air), a
queue worker, the scheduler and Vite. The portal is ready when it prints the
server URL. Keep that terminal open; it is also where the logs go.

### URLs and credentials

| Thing | URL | Credentials |
| --- | --- | --- |
| Portal | http://localhost:8000 | pick a dev identity on the login page |
| Forgejo (Git) | http://127.0.0.1:3000 | `platform-bot` / `platform-local-dev-pass` (org `platform`) |
| Mailpit (mail catcher) | http://127.0.0.1:8025 | none; SMTP on `127.0.0.1:1025` |
| Keycloak (optional OIDC) | http://127.0.0.1:8180 | admin console `admin` / `admin`; realm `platform-local` |
| Image registry | `localhost:5001` | none |
| Local Gateway | http://127.0.0.1:8080 | requires the `Host` header of the app URL |
| Postgres | `postgresql://platform:platform@127.0.0.1:5432/platform` | `platform` / `platform` |
| Valkey (Redis) | `redis://127.0.0.1:6379` | none |

Each environment shows an app URL shaped like
`http://<app>.<tenant>-<app>-<env>.127.0.0.1.sslip.io`. `sslip.io` resolves the
embedded IP; because Envoy Gateway listens on 8080 locally, open the URL with
`:8080` appended, or curl it with a `Host` header (see the checklist).

### Switching to Keycloak sign-in

The static dev identities are the default. To exercise the OIDC adapter:

```shell
make local-oidc
```

Then edit `platform-control/.env`:

```dotenv
IDENTITY_PROVIDER=oidc
```

and restart `make dev`. The login page now says "Sign in with Keycloak" and
redirects to Keycloak. Sign in as `alice`, `bob`, `carol`, `dan` or `eve` with
the password `password` (their emails are `<name>@dev.local`). Use
`http://localhost:8000` for the portal so the redirect URL matches the Keycloak
client; `http://127.0.0.1:8000` will not match.

To go back, set `IDENTITY_PROVIDER=static` and restart `make dev`. Keycloak can
keep running; `make local-down` stops it with everything else.

## Dev identities

The static identities live in `local-dev/dev-identities.yaml`
(`platform-control/.env` points `IDENTITY_STATIC_FILE` at it). Groups are the
only thing that grants access; the roles below are derived from them.

| Identity | Tenant roles | Should be able to | Should not be able to |
| --- | --- | --- | --- |
| `dev-alice` (Alice Owner) | platform admin; owner of `payments` and `sandbox` | create tenants; create/delete apps and environments; edit settings; deploy to dev/staging; see members and audit | deploy an image to prod (prod is promotion-only) |
| `dev-bob` (Bob Developer) | developer in `payments` and `sandbox` | view apps and deployments; edit application settings; deploy to dev and staging | create a tenant; create/delete apps or environments (owner only); deploy to prod |
| `dev-carol` (Carol Approver) | developer + `prod-deployer` in both tenants | everything Bob can; is allowed towards prod by policy | image-deploy to prod (refused until Phase 5 promotion exists) |
| `dev-dan` (Dan Viewer) | viewer in both tenants | view tenants, apps, environments, deployments, members and audit | deploy, edit settings, create anything |
| `dev-eve` (Eve Outsider) | none | sign in | see any tenant (403), deploy, or change anything |

Membership comes from the identity provider. Creating a tenant adds the four
group mappings (`plat-<tenant>-owner`, `-developer`, `-prod-deployer`,
`-viewer`), but it does **not** add the creator to a group, by design: in
production Saviynt governs group membership. Platform admins (Alice) can view
every tenant read-only, so the new tenant opens straight away. To act as an
owner of a new tenant locally, add `plat-<tenant>-owner` to the user in
`local-dev/dev-identities.yaml` (static provider) or in the Keycloak admin
console, then sign in again.

## Feature checklist

Use a scratch application (for example `demo`) inside the `sandbox` tenant and
delete it when you are done. Sign out from the avatar menu at the top right to
change identity. Allow about a minute for Flux to reconcile after a commit.

### 1. Sign in, sign out and switch identity

1. Open http://localhost:8000. You are redirected to `/login`, which lists the
   five dev identities with their groups.
2. Click **Alice Owner**. You land on **Dashboard → Tenants**.
3. Open the avatar menu (top right). It shows your name, email and groups.
4. Click **Sign out**. You return to the login page. Sign in as Bob.

**Expected:** every identity can sign in; the dashboard and navigation change
to match the groups. There is no in-place "switch user" yet — sign out and pick
another identity.

### 2. Dashboard and tenant navigation

1. As Alice, look at the dashboard: two tenant cards with app counts and role
   badges.
2. Open **Sandbox Team**. The tenant page lists applications and shows the
   tabs **Applications**, **Members**, **Audit log**.
3. Use the tenant / app / environment dropdowns in the top bar to move around.

**Expected:** Bob sees both tenants with a `developer` badge; Dan sees both with
`viewer`; Eve sees "You are not a member of any tenant."

### 3. Create a tenant (Alice only)

1. As Alice, click **+ New tenant** (or the same item in the tenant dropdown).
2. Name it `Demo Team`, slug `demo`, submit.

**Expected:** the tenant row, the four `plat-demo-*` group mappings, a Forgejo
repository `platform/demo-deploy`, and a `tenant-demo` Flux Kustomization are
created. Alice lands on the new tenant (platform admins can view every tenant)
but has no role in it yet, so she cannot create apps there until
`plat-demo-owner` is granted (see **Dev identities**).
Bob has no **+ New tenant** button.

### 4. Create an application

1. As Alice, open **Sandbox Team** and click **+ New application**.
2. Name `Demo`, slug `demo`, runtime `Python`, leave the repository URL empty,
   click **Create application**.

**Expected:** the app page shows the new app with a `python` badge, an empty
environment list and the message to create a dev environment. The app starts
with one `web` process on port 8080 (and `/healthz` as health check for Python).

### 5. Application settings

1. Open the app's **Settings** tab. The page shows **Processes**, **Plain
   environment variables**, **Secret names** and **Database**.
2. Add a process: name `worker`, type `worker`, leave the rest at defaults.
   Add a second one of type `job` named `nightly` with trigger `cron` and
   schedule `0 3 * * *`. Add a `handler` named `events` with trigger `event`
   and event type `order.created`.
3. Add an environment variable `GREETING=hello`. Add secret name
   `DATABASE_PASSWORD`. Set **Database** to `postgres`.
4. Save.

**Expected:** "Settings saved." and the version badge increments (v2, v3…).
The environment page's **Cluster** panel lists the extra processes, the
**Resources** panel shows a Postgres card (display-only) and the secret name;
the **Manifests** tab renders the corresponding Knative/Kubernetes objects.

### 6. Settings validation error

1. In **Settings**, set the web process health check to `healthz` (no leading
   slash) and save.

**Expected:** the save is rejected; the Health check field shows
"must start with /". Fix it to `/healthz`. Similar errors appear when a
`handler` or `job` has no trigger, or two processes share a name (the banner
says **Settings are not valid**).

### 7. Manifest preview

1. With the app selected, open **Manifests**.
2. Select a few files in the left list.
3. Open an environment and use its **Manifests** tab as well.

**Expected:** the app view lists the generated base and component files; the
environment view adds `apps/<app>/envs/<env>/...` and
`clusters/local/<namespace>.yaml`. Files start with
`# Generated by the platform. Do not edit.` except
`apps/<app>/components/overrides/kustomization.yaml`, which says it is
human-owned. No secret values ever appear.

### 8. Environments and tier defaults

1. In the app, create an environment named `dev` (tier **dev**, trigger
   **auto**).
2. Create `staging`: the tier becomes **staging** and the trigger defaults to
   **CI-gated**; a scale-to-zero switch appears (off by default).
3. Create `pr-1`: the tier becomes **preview** and the trigger defaults to
   **auto**.

**Expected:** the app page lists the three environments with tier badges. Only
owners can create environments; Bob gets a 403 if he tries the URL directly.

### 9. GitOps: commit and namespace

1. After creating the app and `dev` environment, open
   http://127.0.0.1:3000/platform/sandbox-deploy and look at the latest commit
   (author "Platform Bot", message like `platform: sync tenant sandbox`).
2. Browse `apps/demo/` and `clusters/local/`.
3. Watch Flux and Kubernetes:

```shell
flux --context kind-dev-platform get kustomizations -A
kubectl --context kind-dev-platform get ns | grep sandbox-demo
```

**Expected:** the commit contains `apps/demo/base/`,
`apps/demo/envs/dev/infra/`, `apps/demo/components/overrides/` and
`clusters/local/sandbox-demo-dev.yaml`; Flux creates the namespace
`sandbox-demo-dev` and the Kustomization `sandbox-demo-dev-infra` becomes
Ready. The app Kustomization and Knative Service appear after the first
deployment.

### 10. Deploy an image

1. Open the `dev` environment and click **Deploy**.
2. Enter an image reference, for example
   `localhost:5001/sample/hello-django:<tag>` (the dialog shows the expected
   shape). Find a tag with:

```shell
curl -s http://127.0.0.1:5001/v2/sample/hello-django/tags/list
```

3. Click **Deploy**.

**Expected:** a deployment row appears in **Latest deployments**. Its status
moves `pending → committing → syncing → live` (roughly one Flux interval); the
environment badge moves `Provisioning → Ready`, the URL card fills in, and the
row shows the source ref, short digest and "Bob Developer" (or whoever
deployed). Bob can deploy to dev; Dan's Deploy button is disabled and a direct
POST returns 403.

### 11. Open the app URL

Use the host from the environment's URL:

```shell
HOST=demo.sandbox-demo-dev.127.0.0.1.sslip.io
curl -s -H "Host: $HOST" http://127.0.0.1:8080/
```

Or open `http://$HOST:8080/` in a browser.

**Expected for hello-django:**
`{"app": "hello-django", "tenant": "sandbox", "env": "dev", "message": "hello"}`.
For the seeded `hello-django` app, the same check is
`http://hello-django.sandbox-hello-django-dev.127.0.0.1.sslip.io:8080/`.

### 12. Superseding deployments

1. Deploy tag A to the environment, wait until it is live.
2. Deploy tag B (a different tag from the registry list).

**Expected:** tag B becomes the live deployment; the older row is marked
**superseded** with "Superseded by a newer deployment". **View all
deployments** shows the complete history.

### 13. Scale to zero and cold start

1. Leave the environment idle for about a minute and watch the namespace:

```shell
kubectl --context kind-dev-platform get pods -n sandbox-demo-dev
```

2. When it prints "No resources found", time the first request through the
   Gateway.

**Expected:** the web process scales to zero (the environment card says
**Scale to zero Enabled**); the first request wakes a pod and responds in about
a second (the target is under 3 s). A second request is fast. Dev and preview
scale to zero; staging can opt in; prod always keeps capacity.

### 14. Members

1. Open **Sandbox Team → Members**.

**Expected:** read-only cards for `owner`, `developer`, `prod-deployer` and
`viewer` with the group names (`plat-sandbox-owner`, …). Users appear after
they have signed in at least once; empty roles say nobody has signed in with
that group yet. The page tells you access comes from the identity provider.

### 15. Audit log

1. Open **Sandbox Team → Audit log**.

**Expected:** the latest 50 events for the tenant, with time, actor email,
action (`application.created`, `application.settings_updated`,
`environment.created`, `deployment.created`, `environment.deleted`, …) and
subject. Viewers can read it.

### 16. Permissions

Check each identity against the matrix in **Dev identities**:

1. **Bob** can open an app's Settings and the Deploy dialog on dev, but has no
   **+ New application** and cannot create or delete environments.
2. **Dan** can read everything but the Deploy button is disabled; opening an
   app's Settings returns 403.
3. **Eve** can sign in but `/tenants/sandbox` returns 403 and the dashboard
   says she has no tenants.
4. **Prod:** as Alice create a `prod` environment, then click **Deploy** and
   submit any image. Expected error: **"Prod is deployed by promoting a
   staging digest (Phase 5)"**. Bob gets 403 first. Carol has the
   `prod-deployer` role but hits the same promotion message; image deploys to
   prod are refused for everyone until Phase 5.

### 17. Delete an environment and watch the namespace go away

1. As Alice, open the environment menu (⋯) → **Delete environment** and
   confirm.
2. Watch Forgejo and Flux.

```shell
kubectl --context kind-dev-platform get ns sandbox-demo-dev
```

**Expected:** the environment disappears from the app page. The next tenant
commit removes the generated environment directory and the
`clusters/local/*.yaml` entry; Flux prunes the Flux Kustomization and then the
namespace (usually 2–4 minutes, because the tenant source and Kustomization
each reconcile on a one-minute interval). Deleting the app afterwards removes the
remaining generated app files; the human-owned
`apps/<app>/components/overrides/` scaffold stays, by design.

### 18. The overrides component survives a re-sync

The platform creates `apps/<app>/components/overrides/kustomization.yaml` once
and never overwrites it. Prove it:

1. With the app deployed, open
   `http://127.0.0.1:3000/platform/sandbox-deploy/src/branch/main/apps/demo/components/overrides/kustomization.yaml`
   and edit it in the browser (sign in as `platform-bot` if prompted).
2. Add a harmless patch, for example:

```yaml
apiVersion: kustomize.config.k8s.io/v1alpha1
kind: Component
patches:
  - target:
      group: serving.knative.dev
      version: v1
      kind: Service
      name: demo
    patch: |-
      - op: add
        path: /metadata/labels/demo
        value: "true"
```

3. Commit in Forgejo. Wait for Flux, then check the label:

```shell
kubectl --context kind-dev-platform get ksvc demo -n sandbox-demo-dev \
  -o jsonpath='{.metadata.labels.demo}{"\n"}'
```

4. Back in the portal, change a setting (for example add an env var) and save,
   which triggers a platform re-sync commit.
5. Reload the file in Forgejo.

**Expected:** the label is applied by Flux, and your patch is still in the file
after the platform's commit. If the file is missing, the platform recreates it
on the next sync, but it never edits an existing one.

## Known limitations / not yet built

These are accurate for the current build; they are the next phases, not
regressions.

- **Phase 4 — managed resources and secrets.** Selecting **Database =
  Postgres** only renders the Resources card; no database is provisioned. The
  **Secrets** card shows names only: secret names are rendered into an
  `ExternalSecret`, but there is no UI/API to create, rotate or delete values.
  Locally, put values in `platform-secret-store` with
  `scripts/local-seed-secrets.sh` (key = namespace, property = secret name).
- **Phase 5 — triggers and promotion.** `auto`, `CI-gated` and `manual` are
  stored and displayed, but only the manual **Deploy** dialog runs a
  deployment; there are no source builds, push/CI triggers, or webhook
  receivers. Prod image deploys are refused ("promoting a staging digest")
  because promotion is not implemented. Pre-deploy `job` processes do render a
  Kubernetes Job in the `infra → predeploy → app` Flux chain, but the portal
  does not show the Job's logs or let you enter a migration command. There is no
  outbound webhook delivery (the local webhook catcher is unused) and no
  rollback button.
- **Phase 6 — alerts and notifications.** No alert policies or tenant
  notification channels. Mailpit runs but the platform does not send mail yet.
  The search box / Ctrl+K is a placeholder.
- **Phase 7 — preview environments.** You can create an environment named
  `pr-<id>` manually and it gets the preview tier, but there is no Flux Operator
  `ResourceSet` integration, no PR-driven creation, no preview URL comment and
  no TTL cleanup.
- **Phase 8/9 — portal polish and prod hardening.** No logs or metrics views,
  no terminal, no custom domains/TLS automation (those cards say **Pending**),
  no drift detection, access reports, billing/metering or dedicated prod
  cluster.
- **Identity.** The OIDC adapter has an `entra` provider name, but there is no
  real Entra tenant here; local Keycloak exercises the same code. Microsoft
  Graph group-overage lookup is not implemented, so very large group sets
  would be dropped.
- **Cloud adapters.** The local adapters are the only ones wired: Forgejo for
  Git (`GIT_PROVIDER=forgejo`), the OCI registry for images
  (`IMAGE_REGISTRY=oci`), Kubernetes Secrets via ESO for secrets, kubeconfig /
  in-cluster for status. There is no Artifact Registry, GCP Secret Manager,
  GitHub/Azure DevOps host or Cloud SQL adapter yet.
- **Tenant membership.** Creating a tenant does not add the creator to a role
  group; membership comes from the identity provider (Saviynt-governed groups).
  There is no in-portal access-request flow yet.

## Troubleshooting

Start with the state of everything:

```shell
make local-status
flux --context kind-dev-platform get ks -A
kubectl --context kind-dev-platform get ksvc -A
kubectl --context kind-dev-platform get pods -A | grep -v Running
```

- **Portal unreachable.** Run `make dev` from the repo root. If the cluster or
  Compose services are down, run `make local-up` first. `make local-status`
  shows containers and Flux.
- **Environment stuck in Provisioning.** Check the environment's Flux
  Kustomizations, the Knative Service and events:

  ```shell
  flux --context kind-dev-platform get kustomizations -n flux-system | grep <namespace>
  kubectl --context kind-dev-platform describe ksvc <app> -n <namespace>
  kubectl --context kind-dev-platform get events -n <namespace> --sort-by=.lastTimestamp
  ```

  The usual causes are an image the cluster cannot pull (`localhost:5001/...`
  must exist and the kind mirror must be configured), or an app Kustomization
  waiting on `-infra`. `platform:collect-status` refreshes the portal, but does
  not fix Kubernetes.
- **A commit did not reach the cluster.** The platform commits to Forgejo, then
  Flux picks it up on its interval. Force a reconcile without changing Git:

  ```shell
  flux --context kind-dev-platform reconcile kustomization tenant-sandbox -n flux-system --with-source
  ```

  Use `tenant-payments` for the other tenant. `platform-tenants` only holds
  the per-tenant wiring; the tenant Kustomization is what applies a tenant's
  deploy repository.

- **Repositories look wrong or a re-sync is needed.**

  ```shell
  cd platform-control
  go run . platform:sync                 # all tenants
  go run . platform:sync --tenant sandbox
  ```

  This rewrites generated files and the platform-owned Flux wiring. It never
  overwrites `components/overrides/`.
- **Status looks stale.** Run `cd platform-control && go run . platform:collect-status`.
  The scheduler also runs it every 15 seconds while `make dev` is up.
- **Where are the logs?** `make dev` prints server, queue, scheduler and Vite
  output in one terminal (`LOG_CHANNEL=stderr`). Compose services have their
  own logs: `podman logs -f dev-platform-forgejo`,
  `dev-platform-registry`, `dev-platform-postgres`. Flux logs:
  `flux --context kind-dev-platform logs -n flux-system`.
- **Reset the database.** Stop `make dev`, then:

  ```shell
  cd platform-control
  go run . migrate:fresh --seed
  go run . platform:sync
  make dev
  ```

  This drops all tenants, apps, environments and deployments, so delete demo
  apps in the portal first and let Flux prune their namespaces. Seeded apps
  come back without deployments.
- **Rebuild the sample images.** `make sample-images` (or
  `scripts/build-sample-apps.sh`). Pushing a tag creates a new tag; use it in
  the Deploy dialog.
- **419 on a form after a restart.** The CSRF token rotated; refresh the page.
- **Keycloak login fails.** Use `http://localhost:8000` (the client's redirect
  URL is `http://localhost:8000/auth/callback`), make sure `make local-oidc`
  is up, and check `podman logs dev-platform-keycloak`.
- **New apps never scale to zero, or new Services time out.** Check kube-proxy:
  `kubectl --context kind-dev-platform -n kube-system logs ds/kube-proxy | grep -i "sync failed"`.
  The iptables backend stops syncing once Knative has created enough Services
  (the iptables-nft restore batch is capped at 48 KiB). Fresh clusters use
  `kubeProxyMode: nftables` from `local-dev/kind-config.yaml`. A cluster created
  before that change needs `make local-down && make local-up`, which recreates it.
- **Privileged pods fail with `mount src=/dev/bus/usb/... no such file`.** The kind
  node on Podman keeps bind mounts for host devices that were unplugged or
  re-enumerated. Recreate the cluster (`make local-down && make local-up`).
