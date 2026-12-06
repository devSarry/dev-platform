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
    database: string;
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
