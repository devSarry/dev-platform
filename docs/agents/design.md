# Portal UI design spec: match Laravel Cloud's dashboard look

The portal must look and feel like the Laravel Cloud dashboard. Reference screenshot (environment overview): docs/agents/reference-environment.png. The text below fully describes it, so you don't need to view the image.

## Global shell (replaces the current left-sidebar AppLayout)
- **No sidebar.** Full-width white top bar about 56px tall: logo mark on the left (a small dark stacked-squares icon), then a **breadcrumb of switchers**: `[T] Tenant name ⌃⌄  /  [A] app-name · [■] env-name ⌃⌄`.
  - Each crumb has a tiny 20px rounded avatar square with the first letter (light tinted background such as purple-50 with a purple-600 letter; tenant uses a different tint than the app). Environments get a small solid colored square (blue for production/prod, green for dev, amber for staging, violet for preview).
  - The `⌃⌄` (ChevronsUpDown icon) opens a dropdown listing siblings (other tenants the user can view, other apps of the tenant, other environments of the app), with a "+ New …" item at the bottom for users allowed to create.
  - Crumbs only show as deep as the current page (dashboard: none; tenant page: tenant; app page: tenant / app; env page: tenant / app · env).
- Top bar right: a search box placeholder (`Search` with a `Ctrl+K` hint; non-functional is fine), then the user menu (avatar circle with initials; dropdown showing name, email, groups as small badges, and "Sign out").
- **Tab bar** under the top bar (left-aligned, text tabs, active tab dark with a 2px bottom border, inactive tabs gray-500, hover gray-900, full-width bottom border gray-200):
  - Environment level: `Environment` (overview), `Deployments`, `Manifests`, `Settings`.
  - Application level: `Environments`, `Settings` (processes, env vars, secrets), `Manifests`.
  - Tenant level: `Applications`, `Members` (roles → groups, read-only), `Audit log`.
- Page background: very light gray (zinc-50 or #fafafa) below the tab bar. Content is centered with max-width about 1150px and generous top padding (~56px).

## Environment overview page (the screenshot)
- Header row: 40px rounded avatar square with the app's first letter (purple tint), title `app-name · env-name` (app name in gray-900, `· env-name` in gray-500), 20px, medium weight. On the right, a **primary blue `Deploy` button** (blue-600 background, white text, CloudUpload icon, rounded-md; disabled with a tooltip "Deployments arrive in a later phase" until deployments exist), then a `⋯` icon button opening a menu (Edit environment, Delete environment).
- Under the title, small gray meta items with icons: runtime (e.g. ".NET" or "Django/Python") and repository (GitHub icon + `org/repo:branch` or "No repository").
- **Canvas:** a large rounded box (1px gray-200 border, rounded-xl) with a **dotted grid background** (`background-image: radial-gradient(#d4d4d8 1px, transparent 1px); background-size: 16px 16px;` on a gray-50 base), about 32px padding. Inside it are columns of **group panels**: light gray translucent rounded-xl panels (bg zinc-100/70), each with a small gray label at the top-left (e.g. `Network`, `Cluster · local`, `Resources`), holding white **resource cards**. Thin gray connector lines between the groups are nice to have (simple absolutely positioned 1px borders).
- **Resource card:** white, 1px gray-200 border, rounded-lg, subtle shadow-sm. Header row has an icon and a title (14px, medium), sometimes with a gray qualifier (e.g. `Database  production`). Below a divider are rows: gray icon + gray label on the left (13px, gray-500) and the value on the right (13px, gray-900). **Status values** have a 6px dot: gray dot + "Pending", green dot + green text "Enabled"/"Ready", red dot + "Failed", amber dot + "Provisioning".
- Map our platform onto the cards:
  - Group `Network`:
    - Card `Gateway`: rows Route (HTTPRoute) status, TLS ("Pending" locally), Scale-from-zero activator ("Enabled").
    - Card `Domains`: row `Cloud domain` = the env URL (`<ksvc>.<namespace>.127.0.0.1.sslip.io`, or "Pending"), and row `Custom domains` with a `+ Add domain` link (disabled for now).
  - Group `Cluster · <cluster>`:
    - Card `App cluster` (the web process): Compute (`<cpu> · <memory>`), Autoscaling (`min–max` or "Disabled"), Scale to zero ("Enabled" green or "Disabled").
    - One smaller card per other process: handler (Event or cron trigger), job (schedule / pre-deploy), worker (HPA min–max).
    - Card `Namespace`: namespace name, tier, deploy trigger (Auto on push / CI-gated / Manual).
  - Group `Resources`:
    - Card `Database` (only when resources.database = postgres): Type "Postgres 17", Database `<tenant>_<app>_<env>`, Status Pending.
    - Card `Secrets`: list of secret names (never values), source "Secret Manager (ESO)".
- Below the canvas, a section heading `Latest deployments` (16px, medium) and a white bordered list. Rows show a status icon (red x-circle for failed, green check for succeeded, spinner for running), short commit sha in monospace, commit message, and on the right "Deployed from `main` 4 hours ago by Name". Until deployments exist, show an empty-state row: "No deployments yet".

## Other pages, same language
- Dashboard (no crumbs): a "Tenants" heading plus a grid of cards (avatar square, name, slug, your roles as small badges, app count). Admins see a `+ New tenant` button (secondary style: white with gray border).
- Tenant > Applications: list/grid of app cards (avatar, name, runtime icon or label, environment chips with colored squares), with `+ New application` for owners.
- App > Environments: one row card per environment (colored square, name, tier badge, status dot, URL), with `+ New environment`.
- Forms (create tenant, app, environment, settings): a centered white card with a max width of about 640px, labels at 13px medium gray-900, inputs 36px tall with a 1px gray-300 border, rounded-md, and a blue focus ring. Section dividers use a small gray uppercase-free title. The settings processes editor is a table-like list of process cards with "+ Add process". Error text is red-600 at 12px under the field. The primary action is the blue button bottom-right; Cancel is a ghost button.
- Flash messages: a small toast-like banner at the top of the content area (green check plus text).

## Implementation notes
- Use **lucide-react** for icons (`npm install lucide-react`). Use Tailwind only, no other UI libraries. Keep the components in `resources/js/components/ui/` (Button variants: primary blue, secondary white/bordered, ghost; Card; Badge; StatusDot; Avatar square; Tabs; Dropdown built with a simple headless pattern; Input; Select; Textarea).
- Typography: the system UI / Inter stack, base 14px, tight headings. Neutral palette is zinc; the accent is blue-600.
- Keep `npm run types:check`, `npm run check` and `npm run build` passing.

## More reference screens (Dec 6): open them with your read tool
Screenshots are in `/home/jonathan/code/dev-platform/docs/`:
- `app-configuration-1.png`: **App cluster settings drawer**
- `app-configuration-2.png`: **Add resource menu**
- `app-configuration-3.png`: **Edge network drawer**
- `app-configuration-monitoring.png`: **Monitoring tab**
- `repo-onboarding-1.png`, `reop-onboarding-2.png`, `repo-onboarding-3.png`: **Create application wizard**
- `tenant-overview.png` (if present): **tenant Overview**

### Environment tabs
`Environment`, `Deployments`, `Commands`, `Monitoring`, `Settings`. Manifests stays as an extra tab at the end, since it's ours and not in Laravel Cloud.

### Right-side drawer (Sheet)
Clicking a canvas card (App cluster, Edge network, a resource) opens a sheet on the right instead of navigating:
- About 600px wide, full height, white, rounded-xl, with a large shadow. The page behind is dimmed with a white/gray overlay.
- Title at 18px medium, subtitle in gray with a blue "Learn more" link.
- A tab row (General / Autoscaling / Advanced, or Cache / Response rules / Firewall).
- Settings rows: title at 14px medium with a gray description underneath on the left, and a control on the right (toggle switch, number input with a suffix such as "minutes", or select). Nested settings sit in a gray-50 inset box.
- A sticky footer with gray info text on the left (e.g. "This cluster will cost up to $6/mo"), a white `Cancel` button and a **black** `Update` button on the right.
Build one reusable `Sheet` component.

### Add resource card and menu
- On the canvas, the third column shows an "Add resource" card (grid icon, "Add resource", subtitle "Database, cache, bucket, email…") with a chevron.
- Clicking it opens a **dark** dropdown (zinc-900 background, white text). Each item has an icon, a title and a gray subtitle: Database "Create or connect a database", Cache "Create or connect a cache", Bucket "Create or connect object storage", Email "Connect an SMTP relay to send emails". There is no WebSockets item.
- The canvas also has a floating toolbar centered at the bottom with three icon dropdowns (network, cluster, resources) that offer the same add actions.

### Monitoring tab
- A two-column layout. On the left, a "Monitoring" title and a vertical sub-nav (Overview, Requests, Metrics, Logs); the active item has a gray-100 rounded background.
- On the right, the content: chart cards in a grid. Overview has a large requests card and a side card, then smaller cards.
- Before the first live deployment, show a blurred skeleton of those cards with a centered "Deploy to start monitoring" empty state (chart icon, title, gray text).
- Logs view: a monospace log table (time, process/revision, level, message), a search box, process and level filters, a time range, and a "Live" tail toggle.

### Empty deployments
A dotted-pattern panel with a cloud-upload icon, "No deployments yet", "Run your first deployment to get started." and a blue Deploy button.

### Tenant Overview (described from the screenshot the product owner shared)
- Tenant-level tabs: `Overview`, `Applications`, `Resources`, `Network`, `Usage`, `Settings`.
- Header: avatar square plus the tenant name (20px). On the right, a "Search environments" input and a **black** "+ New application" button.
- An environments table in a white bordered card:
  - Columns: "Environments" (sortable), "Requests (10h)", "Latest deployment" (sorted by default).
  - Each row has: the app avatar, `app · env` with the URL underneath in gray; the request count with "0% errors" underneath and a faint sparkline; and the latest deployment (red x / green check icon, commit message, then "main · 13 hours ago by Name", or "No deployment yet"), plus a `⋯` menu.
- Below, two equal cards side by side:
  - **Alerts**: dotted pattern, bell icon, "No active alerts", "Your environments and resources are all running normally."
  - **Active previews**: pull-request icon, "No active previews", "A live environment for every pull request." plus a "Learn more" link.

### Environment Settings page (`docs/app-configuration-setting.png`)
- A two-column layout like Monitoring. On the left, a "Settings" title, then small group labels ("Environment", "Application") with sub-nav items (General, Deployments, Network, Preview environments / General); the active item has a gray-100 background.
- On the right, a section card: gray-50 header with the section title, a description and a "Learn more" link. Under it, a white inner card with rows split by dividers. Each row has a title, a gray description, and on the right a control (toggle, or a white "Configure" button that opens a Sheet).
- A code block uses a dark navy panel (#111827-ish), line numbers in a darker gutter, and syntax-tinted monospace text. Use this for the CI integration snippet, which replaces "Build commands" because the platform does not build images.
