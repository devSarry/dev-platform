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

export interface SharedProps {
    app: { name: string };
    auth: { user: AuthUser | null };
    nav: { tenants: NavTenant[] };
    flash: { status?: string | null };
    [key: string]: unknown;
}
