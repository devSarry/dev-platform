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
    status_checked_at: string | null;
    namespace: string;
    scale_to_zero: boolean | null;
}

export interface EnvironmentDetail extends EnvironmentSummary {
    cluster: string;
    env: EnvVar[];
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
