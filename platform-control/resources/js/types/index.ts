export interface AuthUser {
    id: number;
    name: string;
    email: string;
    groups: string[];
    provider: string;
}

export interface NavTenant {
    slug: string;
    name: string;
    roles: string[];
}

export interface NavApp {
    slug: string;
    name: string;
    runtime: string;
}

export interface NavEnv {
    name: string;
    tier: string;
}

export interface TenantRef {
    slug: string;
    name: string;
}

export interface ApplicationRef {
    slug: string;
    name: string;
}

export interface ApplicationDetail extends ApplicationRef {
    runtime: string;
    repository_url: string | null;
}

export interface Process {
    name: string;
    type: string;
    command: string;
    port: number;
    healthCheck: string;
    cpu: string;
    memory: string;
    minScale: number;
    maxScale: number;
    trigger_kind: string;
    trigger_value: string;
}

export interface EnvVar {
    key: string;
    value: string;
}

export interface Settings {
    processes: Process[];
    secrets: string[];
}

export interface EnvironmentResource {
    id: number;
    kind: string;
    status: string;
    error: string | null;
    summary: Record<string, string>;
    env: { name: string; value: string }[];
    secret_names: string[];
}

export interface TenantResource extends EnvironmentResource {
    application_slug: string;
    application_name: string;
    environment: string;
    path: string;
}

export interface EnvironmentSummary {
    name: string;
    tier: string;
    deploy_trigger: string;
    status: string;
    status_message: string | null;
    url: string | null;
    latest_revision: string | null;
    status_checked_at: string | null;
    namespace: string;
    scale_to_zero: boolean | null;
}

export interface SecretStatus {
    name: string;
    set: boolean;
}

export interface ComputePreset {
    name: string;
    label: string;
    cpu: string;
    memory: string;
    vcpu: number;
    gib: number;
}

export interface ClusterProcess {
    name: string;
    type: string;
    compute: string;
    compute_label: string;
    cpu: string;
    memory: string;
    min: number;
    max: number;
    target: number;
    scale_to_zero: boolean;
    sleep_after_minutes: number;
    wake_up_interval_minutes: number;
    command: string;
    port: number;
    health_check: string;
    trigger_kind: string;
    trigger_value: string;
    vcpu: number;
    gib: number;
    monthly_cost: number;
}

export interface ClusterSettings {
    processes: ClusterProcess[];
    presets: ComputePreset[];
    scheduler: boolean;
    can_manage: boolean;
    prod: boolean;
    price_per_vcpu: number;
    price_per_gib: number;
    minimum_sleep_minutes: number;
    preview_max_instances: number;
    prod_min_instances: number;
}

export interface SecretRow extends SecretStatus {
    updated_at: string | null;
    updated_by: string;
}

export interface Deployment {
    id: number;
    status: string;
    status_message: string | null;
    image_repository: string;
    image_digest: string;
    short_digest: string;
    source_ref: string | null;
    commit_sha: string | null;
    commit_message: string | null;
    branch: string | null;
    trigger: string;
    git_commit: string | null;
    config_generation: number;
    settings_changed: boolean;
    triggered_by_name: string;
    started_at: string;
    finished_at: string | null;
    created_at: string;
}

export interface DeploymentPagination {
    page: number;
    last_page: number;
    total: number;
    prev: string;
    next: string;
}

export interface CommandRun {
    id: number;
    command: string;
    args: string[];
    process: string;
    status: 'pending' | 'committed' | 'running' | 'succeeded' | 'failed' | 'expired';
    exit_code: number | null;
    started_at: string | null;
    finished_at: string | null;
    created_at: string;
    git_commit: string | null;
    triggered_by_name: string;
    duration_seconds: number | null;
}

export interface CommandProcess {
    name: string;
    type: string;
    command: string;
}

export interface CommandOutput {
    command: CommandRun;
    lines: LogLine[];
    available: boolean;
    message: string;
}

export interface CommandEnvironment {
    name: string;
    tier: string;
    namespace: string;
    status: string;
}

export interface EnvironmentDetail extends EnvironmentSummary {
    cluster: string;
    env: EnvVar[];
    secrets_generation?: number;
}

export interface SharedProps {
    app: { name: string };
    auth: {
        user: AuthUser | null;
        can?: {
            createTenant?: boolean;
            createApplication?: boolean;
            createEnvironment?: boolean;
        };
    };
    nav: {
        tenants: NavTenant[];
        tenant: NavTenant | null;
        apps: NavApp[];
        app: NavApp | null;
        envs: NavEnv[];
        env: NavEnv | null;
    };
    flash: { status?: string | null; error?: string | null };
    platform: { domainSuffix: string; cluster: string; secretStore: string };
    errors?: Record<string, string>;
    [key: string]: unknown;
}

export interface MonitoringPoint {
    time: string;
    value: number;
}

export interface MonitoringSeries {
    name: string;
    points: MonitoringPoint[];
}

export interface MonitoringTotals {
    requests: number;
    errors: number;
    error_rate: number;
}

export interface MonitoringOverview {
    requests: MonitoringPoint[];
    error_rate: MonitoringPoint[];
    latency_p50: MonitoringPoint[];
    latency_p95: MonitoringPoint[];
    instances: MonitoringPoint[];
    cpu: MonitoringSeries[];
    memory: MonitoringSeries[];
    totals: MonitoringTotals;
}

export interface RevisionRequests {
    revision: string;
    requests: number;
    errors: number;
    error_rate: number;
    latency_p95: number;
}

export interface RequestBreakdown {
    classes: MonitoringSeries[];
    revisions: RevisionRequests[];
}

export interface MonitoringProcess {
    name: string;
    type: string;
    cpu: string;
    memory: string;
}

export interface MonitoringEnvironment {
    name: string;
    tier: string;
    namespace: string;
    status: string;
    url: string | null;
    latest_revision: string | null;
}

export interface MonitoringFilters {
    range: string;
    process: string;
    level: string;
    q: string;
    system: boolean;
    since: string;
    limit: number;
}

export interface LogLine {
    time: string;
    pod: string;
    container: string;
    process: string;
    revision: string;
    level: string;
    message: string;
}

export interface RangeOption {
    value: string;
    label: string;
}

export interface ActiveAlert {
    severity: string;
    title: string;
    description: string;
    since: string;
}

export interface AlertRuleSummary {
    id: number;
    name: string;
    condition: string;
    severity: string;
    enabled: boolean;
    muted_until: string | null;
}

export interface NotificationCategories {
    deployments: 'all' | 'failures' | 'off';
    alerts: boolean;
    environment_changes: boolean;
    resource_changes: boolean;
}

export interface NotificationChannelView {
    id: number;
    kind: 'slack' | 'email';
    name: string;
    target: string;
    is_default: boolean;
    categories: NotificationCategories;
    created_at: string;
}

export interface AlertRuleView extends AlertRuleSummary {
    key: string;
    expr: string | null;
    threshold: number;
    for_duration: string;
    custom: boolean;
    channel_ids: number[];
    channel_names: string[];
}

export interface AlertGroup {
    application: { slug: string; name: string };
    environment: { name: string; tier: string };
    rules: AlertRuleView[];
    channel_ids: number[];
    channel_names: string[];
    can_edit: boolean;
    prod: boolean;
}

export interface ChannelOption {
    id: number;
    name: string;
    kind: string;
}
