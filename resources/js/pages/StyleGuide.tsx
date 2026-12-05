import { useEffect, useState, type ReactNode } from 'react';

import {
    Alert,
    Badge,
    Button,
    Card,
    CardContent,
    CardDescription,
    CardFooter,
    CardHeader,
    CardTitle,
    Checkbox,
    Field,
    Input,
    Select,
    Switch,
    Textarea,
    cx,
} from '../components/ui';

const sections = [
    { id: 'foundations', label: 'Overview' },
    { id: 'color', label: 'Color' },
    { id: 'typography', label: 'Typography' },
    { id: 'shape', label: 'Shape & elevation' },
    { id: 'buttons', label: 'Buttons' },
    { id: 'forms', label: 'Forms' },
    { id: 'feedback', label: 'Badges & alerts' },
    { id: 'cards', label: 'Cards' },
    { id: 'data', label: 'Data display' },
    { id: 'navigation', label: 'Navigation' },
];

const cloudSwatches = [
    { name: 'cloud', hex: '#0057FF', className: 'bg-cloud' },
    { name: 'cloud-2', hex: '#F5F9FF', className: 'bg-cloud-2' },
    { name: 'cloud-3', hex: '#E9F3FF', className: 'bg-cloud-3' },
    { name: 'cloud-4', hex: '#D9EBFF', className: 'bg-cloud-4' },
    { name: 'cloud-5', hex: '#C7E1FF', className: 'bg-cloud-5' },
    { name: 'cloud-6', hex: '#B2D4FF', className: 'bg-cloud-6' },
    { name: 'cloud-7', hex: '#98C1FF', className: 'bg-cloud-7' },
    { name: 'cloud-8', hex: '#71A8FF', className: 'bg-cloud-8' },
    { name: 'cloud-9', hex: '#006AFF', className: 'bg-cloud-9' },
    { name: 'cloud-10', hex: '#005CEC', className: 'bg-cloud-10' },
    { name: 'cloud-11', hex: '#0060F0', className: 'bg-cloud-11' },
    { name: 'cloud-12', hex: '#082E6D', className: 'bg-cloud-12' },
];

const slateSwatches = [
    { name: 'slate-1', hex: '#FCFCFD', className: 'bg-slate-1' },
    { name: 'slate-2', hex: '#F9F9FB', className: 'bg-slate-2' },
    { name: 'slate-3', hex: '#F0F0F3', className: 'bg-slate-3' },
    { name: 'slate-4', hex: '#E8E8EC', className: 'bg-slate-4' },
    { name: 'slate-5', hex: '#E0E1E6', className: 'bg-slate-5' },
    { name: 'slate-6', hex: '#D9D9E0', className: 'bg-slate-6' },
    { name: 'slate-7', hex: '#CDCED6', className: 'bg-slate-7' },
    { name: 'slate-8', hex: '#B9BBC6', className: 'bg-slate-8' },
    { name: 'slate-9', hex: '#8B8D98', className: 'bg-slate-9' },
    { name: 'slate-10', hex: '#80838D', className: 'bg-slate-10' },
    { name: 'slate-11', hex: '#60646C', className: 'bg-slate-11' },
    { name: 'slate-12', hex: '#1C2024', className: 'bg-slate-12' },
];

const semanticSwatches = [
    { name: 'surface', hex: 'page', className: 'bg-surface' },
    { name: 'surface-raised', hex: 'card', className: 'bg-surface-raised' },
    { name: 'surface-sunken', hex: 'well', className: 'bg-surface-sunken' },
    { name: 'ink', hex: 'text', className: 'bg-ink' },
    { name: 'body', hex: 'text', className: 'bg-body' },
    { name: 'muted', hex: 'text', className: 'bg-muted' },
    { name: 'rule', hex: 'border', className: 'bg-rule' },
    { name: 'hairline', hex: 'border', className: 'bg-hairline' },
];

const statusSwatches = [
    { name: 'positive', hex: '#208368', className: 'bg-positive' },
    { name: 'positive-soft', hex: '#E6F7ED', className: 'bg-positive-soft' },
    { name: 'warning', hex: '#AD5700', className: 'bg-warning' },
    { name: 'warning-soft', hex: '#FFF7D6', className: 'bg-warning-soft' },
    { name: 'danger', hex: '#CA244D', className: 'bg-danger' },
    { name: 'danger-soft', hex: '#FEEAED', className: 'bg-danger-soft' },
];

export default function StyleGuide() {
    const [dark, setDark] = useState(false);
    const [notifications, setNotifications] = useState(true);
    const [autoDeploy, setAutoDeploy] = useState(false);

    useEffect(() => {
        const root = document.documentElement;
        root.classList.toggle('dark', dark);

        return () => root.classList.remove('dark');
    }, [dark]);

    return (
        <div className="min-h-screen bg-surface text-ink">
            <header className="sticky top-0 z-50 border-b border-rule bg-surface/80 backdrop-blur-xl">
                <div className="mx-auto flex h-16 max-w-[1400px] items-center gap-3 px-5 lg:px-8">
                    <div className="flex size-8 items-center justify-center rounded-lg bg-cloud text-white shadow-field">
                        <CloudMark className="size-5" />
                    </div>
                    <div className="flex items-baseline gap-2.5">
                        <span className="text-sm font-semibold tracking-[-0.01em]">Laravel Cloud</span>
                        <span className="hidden text-xs text-muted sm:inline">Design system</span>
                    </div>
                    <div className="ml-auto flex items-center gap-2">
                        <span className="hidden rounded-full border border-rule bg-surface-raised px-2.5 py-1 font-mono text-[11px] text-muted sm:inline">
                            Tailwind v4
                        </span>
                        <Button
                            variant="secondary"
                            size="sm"
                            aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'}
                            onClick={() => setDark((value) => !value)}
                        >
                            {dark ? <SunIcon className="size-4" /> : <MoonIcon className="size-4" />}
                            <span className="hidden sm:inline">{dark ? 'Light' : 'Dark'}</span>
                        </Button>
                    </div>
                </div>
            </header>

            <div className="mx-auto flex max-w-[1400px] gap-12 px-5 py-10 lg:px-8 lg:py-14">
                <aside className="hidden w-52 shrink-0 lg:block">
                    <nav className="sticky top-28 space-y-1">
                        <p className="mb-3 px-2 font-mono text-[10px] tracking-[0.12em] text-muted uppercase">
                            On this page
                        </p>
                        {sections.map((section) => (
                            <a
                                key={section.id}
                                href={`#${section.id}`}
                                className="block rounded-md px-2 py-1.5 text-[13px] text-body transition-colors hover:bg-shade-3 hover:text-ink"
                            >
                                {section.label}
                            </a>
                        ))}
                    </nav>
                </aside>

                <main className="min-w-0 flex-1 space-y-20">
                    <Hero />

                    <Section
                        id="foundations"
                        title="Foundations"
                        description="The visual language behind Laravel Cloud: a quiet neutral canvas, a single electric blue accent, and precise 1px rules."
                    >
                        <div className="grid gap-4 sm:grid-cols-3">
                            <Principle
                                title="Quiet by default"
                                body="White and near-white surfaces carry the interface. Color is reserved for actions, selection, and status."
                            />
                            <Principle
                                title="Rules over shadows"
                                body="Hairline borders define structure. Shadows are short, soft, and only lift interactive controls."
                            />
                            <Principle
                                title="One accent"
                                body="Cloud blue is the only brand accent. Neutrals do the rest, with status colors used sparingly."
                            />
                        </div>

                        <div className="mt-4 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                            <TokenCard label="Font" value="Inter" meta="14px / 20px base" />
                            <TokenCard label="Radius" value="6px" meta="rounded-md controls" />
                            <TokenCard label="Accent" value="#0057FF" meta="Cloud blue" />
                            <TokenCard label="Grid" value="4px" meta="spacing base unit" />
                        </div>
                    </Section>

                    <Section
                        id="color"
                        title="Color"
                        description="Palettes are copied from the compiled Cloud stylesheet. Use semantic tokens in components and the raw ramps for illustration."
                    >
                        <SubHeading>Brand & accent</SubHeading>
                        <SwatchGrid colors={cloudSwatches} />

                        <SubHeading className="mt-10">Neutrals</SubHeading>
                        <SwatchGrid colors={slateSwatches} />

                        <SubHeading className="mt-10">Semantic surfaces</SubHeading>
                        <SwatchGrid colors={semanticSwatches} columns="grid-cols-2 sm:grid-cols-4 lg:grid-cols-8" />

                        <SubHeading className="mt-10">Status</SubHeading>
                        <SwatchGrid colors={statusSwatches} columns="grid-cols-2 sm:grid-cols-3 lg:grid-cols-6" />
                    </Section>

                    <Section
                        id="typography"
                        title="Typography"
                        description="Inter is used across the product UI. Display and title sizes carry a tighter tracking; body copy stays at a comfortable 14–15px."
                    >
                        <div className="divide-y divide-rule overflow-hidden rounded-xl border border-rule bg-surface-raised">
                            <TypeRow
                                label="Display · 48 / 1.05"
                                sample="The cloud that understands."
                                className="text-display"
                            />
                            <TypeRow
                                label="Title · 30 / 1.15"
                                sample="Create a new application"
                                className="text-title"
                            />
                            <TypeRow
                                label="Heading · 18 / 600"
                                sample="Production environment"
                                className="text-lg font-semibold tracking-[-0.015em]"
                            />
                            <TypeRow
                                label="Body · 14 / 1.7"
                                sample="Deploy Laravel, Rails, Python, Rust, Node, and Go apps on one fully managed platform."
                                className="text-sm/6 text-body"
                            />
                            <TypeRow
                                label="Small · 12 / 1.6"
                                sample="Last deployed 2 minutes ago from main."
                                className="text-xs text-body"
                            />
                            <TypeRow
                                label="Mono · 12"
                                sample="git push origin main · 8f3c2a1"
                                className="font-mono text-xs text-body"
                            />
                        </div>
                    </Section>

                    <Section
                        id="shape"
                        title="Shape & elevation"
                        description="Controls use a 6px radius; cards move up to 8px and 12px. Elevation is deliberately shallow."
                    >
                        <div className="grid gap-4 lg:grid-cols-2">
                            <Card>
                                <CardHeader>
                                    <div>
                                        <CardTitle>Radius</CardTitle>
                                        <CardDescription>
                                            Small, consistent, never pill-shaped for containers.
                                        </CardDescription>
                                    </div>
                                </CardHeader>
                                <CardContent className="grid grid-cols-5 gap-3">
                                    {[
                                        ['4px', 'rounded-sm'],
                                        ['6px', 'rounded-md'],
                                        ['8px', 'rounded-lg'],
                                        ['12px', 'rounded-xl'],
                                        ['16px', 'rounded-2xl'],
                                    ].map(([label, radius]) => (
                                        <div key={label} className="text-center">
                                            <div
                                                className={cx('h-14 border border-hairline bg-surface-sunken', radius)}
                                            />
                                            <p className="mt-2 font-mono text-[10px] text-muted">{label}</p>
                                        </div>
                                    ))}
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <div>
                                        <CardTitle>Elevation</CardTitle>
                                        <CardDescription>
                                            Shadows are paired with a hairline, never used alone.
                                        </CardDescription>
                                    </div>
                                </CardHeader>
                                <CardContent className="grid grid-cols-3 gap-4">
                                    {[
                                        ['field', 'shadow-field'],
                                        ['card', 'shadow-card'],
                                        ['popover', 'shadow-popover'],
                                    ].map(([label, shadow]) => (
                                        <div key={label} className="text-center">
                                            <div
                                                className={cx(
                                                    'grid h-16 place-items-center rounded-lg border border-rule bg-surface-raised',
                                                    shadow,
                                                )}
                                            >
                                                <span className="size-2 rounded-full bg-cloud" />
                                            </div>
                                            <p className="mt-2 font-mono text-[10px] text-muted">{label}</p>
                                        </div>
                                    ))}
                                </CardContent>
                            </Card>
                        </div>
                    </Section>

                    <Section
                        id="buttons"
                        title="Buttons"
                        description="Near-black is the primary action, matching the Cloud marketing and auth surfaces. Blue is available for in-product emphasis."
                    >
                        <Card>
                            <CardHeader>
                                <div>
                                    <CardTitle>Variants</CardTitle>
                                    <CardDescription>
                                        Use one primary action per view. Secondary sits beside it.
                                    </CardDescription>
                                </div>
                                <Badge tone="neutral">5 variants</Badge>
                            </CardHeader>
                            <CardContent className="space-y-6">
                                <Row label="Default">
                                    <Button>Get started</Button>
                                    <Button variant="accent">Create application</Button>
                                    <Button variant="secondary">Cancel</Button>
                                    <Button variant="ghost">Learn more</Button>
                                    <Button variant="danger">Delete</Button>
                                </Row>
                                <Row label="Sizes">
                                    <Button size="sm">Small</Button>
                                    <Button size="md">Medium</Button>
                                    <Button size="lg">Large</Button>
                                </Row>
                                <Row label="With icon">
                                    <Button>
                                        Deploy now
                                        <ArrowRightIcon className="size-4" />
                                    </Button>
                                    <Button variant="secondary">
                                        <PlusIcon className="size-4" />
                                        Add domain
                                    </Button>
                                    <Button variant="secondary" className="size-9 px-0" aria-label="Search">
                                        <SearchIcon className="size-4" />
                                    </Button>
                                </Row>
                                <Row label="Disabled">
                                    <Button disabled>Deploying…</Button>
                                    <Button variant="secondary" disabled>
                                        Cancel
                                    </Button>
                                </Row>
                            </CardContent>
                        </Card>
                    </Section>

                    <Section
                        id="forms"
                        title="Forms"
                        description="Fields use a white surface, a 1px hairline, and a soft 4px blue focus ring. Labels stay 13px and medium weight."
                    >
                        <div className="grid gap-4 lg:grid-cols-2">
                            <Card>
                                <CardHeader>
                                    <div>
                                        <CardTitle>Text fields</CardTitle>
                                        <CardDescription>Default, hint, error, and disabled states.</CardDescription>
                                    </div>
                                </CardHeader>
                                <CardContent className="space-y-5">
                                    <Field
                                        label="Application name"
                                        htmlFor="app-name"
                                        hint="Lowercase letters, numbers, and dashes."
                                    >
                                        <Input id="app-name" defaultValue="acme-production" />
                                    </Field>
                                    <Field
                                        label="Git repository"
                                        htmlFor="repo"
                                        error="This repository is already connected to another application."
                                    >
                                        <Input id="repo" invalid defaultValue="acme/storefront" />
                                    </Field>
                                    <Field label="Region" htmlFor="region">
                                        <Select id="region" defaultValue="us-east-1">
                                            <option value="us-east-1">US East (N. Virginia)</option>
                                            <option value="us-west-2">US West (Oregon)</option>
                                            <option value="eu-central-1">EU Central (Frankfurt)</option>
                                        </Select>
                                    </Field>
                                    <Field label="Disabled" htmlFor="disabled-field">
                                        <Input id="disabled-field" disabled defaultValue="Managed by Laravel Cloud" />
                                    </Field>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <div>
                                        <CardTitle>Textarea & selection</CardTitle>
                                        <CardDescription>Hints and descriptions use 12px muted text.</CardDescription>
                                    </div>
                                </CardHeader>
                                <CardContent className="space-y-6">
                                    <Field
                                        label="Environment variables"
                                        htmlFor="env"
                                        hint="One KEY=value pair per line."
                                    >
                                        <Textarea id="env" defaultValue={'APP_ENV=production\nAPP_DEBUG=false'} />
                                    </Field>
                                    <div className="space-y-3">
                                        <Checkbox
                                            id="pr-previews"
                                            label="Enable preview deployments"
                                            description="Create an environment for every pull request."
                                            defaultChecked
                                        />
                                        <Checkbox
                                            id="health-checks"
                                            label="Health checks"
                                            description="Ping your application after each deploy."
                                        />
                                    </div>
                                    <div className="space-y-4 border-t border-rule pt-5">
                                        <Switch
                                            checked={notifications}
                                            onCheckedChange={setNotifications}
                                            label="Deployment notifications"
                                            description="Send an email when a deployment finishes."
                                        />
                                        <Switch
                                            checked={autoDeploy}
                                            onCheckedChange={setAutoDeploy}
                                            label="Deploy on push"
                                            description="Deploy automatically when main changes."
                                        />
                                    </div>
                                </CardContent>
                            </Card>
                        </div>
                    </Section>

                    <Section
                        id="feedback"
                        title="Badges & alerts"
                        description="Status is expressed with tinted backgrounds, a matching border, and a small dot. Alerts use the same palette at full width."
                    >
                        <div className="grid gap-4 lg:grid-cols-2">
                            <Card>
                                <CardHeader>
                                    <div>
                                        <CardTitle>Badges</CardTitle>
                                        <CardDescription>Compact labels for state and metadata.</CardDescription>
                                    </div>
                                </CardHeader>
                                <CardContent className="space-y-5">
                                    <Row label="With dot">
                                        <Badge tone="positive" dot>
                                            Healthy
                                        </Badge>
                                        <Badge tone="cloud" dot>
                                            Deploying
                                        </Badge>
                                        <Badge tone="warning" dot>
                                            Degraded
                                        </Badge>
                                        <Badge tone="danger" dot>
                                            Failed
                                        </Badge>
                                        <Badge tone="neutral" dot>
                                            Paused
                                        </Badge>
                                    </Row>
                                    <Row label="Plain">
                                        <Badge tone="neutral">Production</Badge>
                                        <Badge tone="cloud">main</Badge>
                                        <Badge tone="positive">+12.4%</Badge>
                                        <Badge tone="warning">Needs attention</Badge>
                                    </Row>
                                </CardContent>
                            </Card>

                            <div className="space-y-3">
                                <Alert tone="info" title="A new runtime is available">
                                    Go 1.24 is ready to deploy. Update your build command to try it.
                                </Alert>
                                <Alert tone="positive" title="Deployment succeeded">
                                    acme-production is live in us-east-1.
                                </Alert>
                                <Alert tone="warning" title="Approaching your spending limit">
                                    You have used 82% of this month's budget.
                                </Alert>
                                <Alert tone="danger" title="Deployment failed">
                                    The build exited with code 1. Check the deploy log for details.
                                </Alert>
                            </div>
                        </div>
                    </Section>

                    <Section
                        id="cards"
                        title="Cards"
                        description="Applications, metrics, and empty states share one recipe: hairline border, 8–12px radius, white surface, and tight internal spacing."
                    >
                        <div className="grid gap-4 lg:grid-cols-3">
                            <Card>
                                <CardContent>
                                    <div className="flex items-start justify-between gap-3">
                                        <div className="flex min-w-0 items-center gap-3">
                                            <div className="grid size-10 shrink-0 place-items-center rounded-lg border border-rule bg-surface-sunken text-cloud">
                                                <CloudMark className="size-5" />
                                            </div>
                                            <div className="min-w-0">
                                                <p className="truncate text-sm font-semibold">acme-production</p>
                                                <p className="truncate text-xs text-muted">acme/storefront</p>
                                            </div>
                                        </div>
                                        <Badge tone="positive" dot>
                                            Healthy
                                        </Badge>
                                    </div>
                                    <div className="mt-5 grid grid-cols-3 gap-2">
                                        {[
                                            ['CPU', '24%'],
                                            ['Memory', '38%'],
                                            ['Replicas', '3'],
                                        ].map(([label, value]) => (
                                            <div
                                                key={label}
                                                className="rounded-md border border-rule bg-surface-sunken px-2.5 py-2"
                                            >
                                                <p className="text-[10px] text-muted">{label}</p>
                                                <p className="mt-0.5 text-sm font-medium">{value}</p>
                                            </div>
                                        ))}
                                    </div>
                                    <div className="mt-5">
                                        <div className="flex items-center justify-between text-[11px] text-muted">
                                            <span>Deployed 2m ago</span>
                                            <span className="font-mono">main · 8f3c2a1</span>
                                        </div>
                                        <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-shade-3">
                                            <div className="h-full w-4/5 rounded-full bg-cloud" />
                                        </div>
                                    </div>
                                </CardContent>
                                <CardFooter>
                                    <span className="text-xs text-muted">us-east-1</span>
                                    <Button variant="secondary" size="sm">
                                        Open
                                    </Button>
                                </CardFooter>
                            </Card>

                            <Card>
                                <CardContent>
                                    <div className="flex items-center justify-between">
                                        <p className="text-xs font-medium text-body">Requests</p>
                                        <Badge tone="positive">+12.4%</Badge>
                                    </div>
                                    <p className="mt-3 text-3xl font-semibold tracking-[-0.03em]">2.4M</p>
                                    <p className="mt-1 text-xs text-muted">Last 24 hours</p>
                                    <div className="mt-5 flex h-14 items-end gap-1.5">
                                        {[38, 55, 42, 64, 48, 72, 58, 80, 66, 88, 74, 96].map((height, index) => (
                                            <div
                                                key={index}
                                                className={cx(
                                                    'flex-1 rounded-sm',
                                                    index === 11 ? 'bg-cloud' : 'bg-cloud/20',
                                                )}
                                                style={{ height: `${height}%` }}
                                            />
                                        ))}
                                    </div>
                                </CardContent>
                            </Card>

                            <Card className="border-dashed bg-surface-sunken/60 shadow-none">
                                <CardContent className="flex h-full flex-col items-center justify-center py-10 text-center">
                                    <div className="grid size-10 place-items-center rounded-full border border-rule bg-surface-raised text-muted">
                                        <PlusIcon className="size-4" />
                                    </div>
                                    <p className="mt-3 text-sm font-medium">No deployments yet</p>
                                    <p className="mt-1 max-w-[230px] text-xs leading-5 text-body">
                                        Push to your main branch to trigger your first deployment.
                                    </p>
                                    <Button size="sm" className="mt-4">
                                        Create deployment
                                    </Button>
                                </CardContent>
                            </Card>
                        </div>
                    </Section>

                    <Section
                        id="data"
                        title="Data display"
                        description="Tables are borderless inside a card. Rows use 13px text, hover with a sunken surface, and status badges for state."
                    >
                        <Card>
                            <CardHeader>
                                <div>
                                    <CardTitle>Recent deployments</CardTitle>
                                    <CardDescription>acme-production · us-east-1</CardDescription>
                                </div>
                                <Button variant="secondary" size="sm">
                                    View all
                                </Button>
                            </CardHeader>
                            <div className="overflow-x-auto">
                                <table className="w-full min-w-[640px] text-left text-[13px]">
                                    <thead>
                                        <tr className="border-b border-rule bg-surface-sunken text-xs text-muted">
                                            <th className="px-5 py-2.5 font-medium">Environment</th>
                                            <th className="px-5 py-2.5 font-medium">Commit</th>
                                            <th className="px-5 py-2.5 font-medium">Status</th>
                                            <th className="px-5 py-2.5 font-medium">Duration</th>
                                            <th className="px-5 py-2.5 font-medium">Deployed</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y divide-rule">
                                        {[
                                            ['Production', 'main', '8f3c2a1', 'positive', 'Healthy', '42s', '2m ago'],
                                            ['Staging', 'develop', '1c9b7e4', 'cloud', 'Building', '—', '8m ago'],
                                            [
                                                'Preview',
                                                'feature/billing',
                                                'd2a10f8',
                                                'danger',
                                                'Failed',
                                                '18s',
                                                '1h ago',
                                            ],
                                        ].map(([environment, branch, commit, tone, status, duration, deployed]) => (
                                            <tr key={commit} className="transition-colors hover:bg-surface-sunken">
                                                <td className="px-5 py-3 font-medium">{environment}</td>
                                                <td className="px-5 py-3">
                                                    <span className="text-body">{branch}</span>
                                                    <span className="ml-2 font-mono text-[11px] text-muted">
                                                        {commit}
                                                    </span>
                                                </td>
                                                <td className="px-5 py-3">
                                                    <Badge tone={tone as 'positive' | 'cloud' | 'danger'} dot>
                                                        {status}
                                                    </Badge>
                                                </td>
                                                <td className="px-5 py-3 font-mono text-xs text-body">{duration}</td>
                                                <td className="px-5 py-3 text-body">{deployed}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </Card>
                    </Section>

                    <Section
                        id="navigation"
                        title="Navigation"
                        description="Tabs use a 2px Cloud-blue underline. Sidebar items use a soft blue surface and a left rule when active."
                    >
                        <Card>
                            <CardContent className="space-y-9">
                                <div>
                                    <p className="mb-3 font-mono text-[10px] tracking-[0.12em] text-muted uppercase">
                                        Tabs
                                    </p>
                                    <div className="flex gap-6 border-b border-rule">
                                        {['Overview', 'Deployments', 'Logs', 'Settings'].map((tab, index) => (
                                            <button
                                                key={tab}
                                                type="button"
                                                className={cx(
                                                    '-mb-px border-b-2 pb-2.5 text-[13px] font-medium transition-colors',
                                                    index === 0
                                                        ? 'border-cloud text-ink'
                                                        : 'border-transparent text-body hover:text-ink',
                                                )}
                                            >
                                                {tab}
                                            </button>
                                        ))}
                                    </div>
                                </div>

                                <div className="grid gap-8 lg:grid-cols-[220px_1fr]">
                                    <div>
                                        <p className="mb-3 font-mono text-[10px] tracking-[0.12em] text-muted uppercase">
                                            Sidebar
                                        </p>
                                        <div className="space-y-0.5 rounded-lg border border-rule bg-surface-raised p-1.5">
                                            {['Overview', 'Applications', 'Databases', 'Caches', 'Storage'].map(
                                                (item, index) => (
                                                    <div
                                                        key={item}
                                                        className={cx(
                                                            'flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-[13px]',
                                                            index === 1
                                                                ? 'bg-cloud-soft font-medium text-cloud-11 dark:text-cloud-7'
                                                                : 'text-body',
                                                        )}
                                                    >
                                                        <span
                                                            className={cx(
                                                                'size-1.5 rounded-full',
                                                                index === 1 ? 'bg-cloud' : 'bg-shade-7',
                                                            )}
                                                        />
                                                        {item}
                                                    </div>
                                                ),
                                            )}
                                        </div>
                                    </div>

                                    <div className="space-y-8">
                                        <div>
                                            <p className="mb-3 font-mono text-[10px] tracking-[0.12em] text-muted uppercase">
                                                Breadcrumb
                                            </p>
                                            <div className="flex flex-wrap items-center gap-1.5 text-[13px]">
                                                <span className="text-muted">Applications</span>
                                                <span className="text-faint">/</span>
                                                <span className="text-muted">acme-production</span>
                                                <span className="text-faint">/</span>
                                                <span className="font-medium text-ink">Deployments</span>
                                            </div>
                                        </div>

                                        <div>
                                            <p className="mb-3 font-mono text-[10px] tracking-[0.12em] text-muted uppercase">
                                                Pagination
                                            </p>
                                            <div className="flex items-center gap-1">
                                                <Button variant="secondary" size="sm" disabled>
                                                    Previous
                                                </Button>
                                                {['1', '2', '3'].map((page) => (
                                                    <button
                                                        key={page}
                                                        type="button"
                                                        className={cx(
                                                            'grid size-8 place-items-center rounded-md text-[13px] font-medium transition-colors',
                                                            page === '1'
                                                                ? 'bg-shade-12 text-shade-1'
                                                                : 'text-body hover:bg-shade-3 hover:text-ink',
                                                        )}
                                                    >
                                                        {page}
                                                    </button>
                                                ))}
                                                <Button variant="secondary" size="sm">
                                                    Next
                                                </Button>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>
                    </Section>

                    <footer className="flex flex-col gap-2 border-t border-rule pt-6 text-xs text-muted sm:flex-row sm:items-center sm:justify-between">
                        <p>Laravel Cloud design system · Tailwind CSS v4 · Inter · IBM Plex Mono</p>
                        <p className="font-mono text-[11px]">/style-guide</p>
                    </footer>
                </main>
            </div>
        </div>
    );
}

function Hero() {
    return (
        <section className="relative overflow-hidden rounded-2xl border border-rule bg-surface-raised">
            <div
                className="pointer-events-none absolute inset-0 bg-dots opacity-60"
                style={{ maskImage: 'radial-gradient(ellipse at top right, black, transparent 68%)' }}
            />
            <div className="relative grid gap-10 p-7 sm:p-10 lg:grid-cols-[1.15fr_1fr] lg:p-12">
                <div className="max-w-2xl">
                    <Badge tone="cloud" dot>
                        Component library · v1.0
                    </Badge>
                    <h1 className="mt-5 text-display text-ink">The cloud that understands your framework.</h1>
                    <p className="mt-4 max-w-lg text-[15px]/6 text-body">
                        A Tailwind v4 design system transcribed from Laravel Cloud: sand-and-slate neutrals, one
                        electric blue accent, hairline rules, and precise, quiet components.
                    </p>
                    <div className="mt-7 flex flex-wrap items-center gap-2">
                        <Button size="lg">
                            Start building
                            <ArrowRightIcon className="size-4" />
                        </Button>
                        <Button
                            variant="secondary"
                            size="lg"
                            onClick={() => document.getElementById('color')?.scrollIntoView({ behavior: 'smooth' })}
                        >
                            Explore tokens
                        </Button>
                    </div>
                    <div className="mt-8 flex flex-wrap items-center gap-x-6 gap-y-3 text-xs text-muted">
                        <span className="flex items-center gap-1.5">
                            <span className="size-1.5 rounded-full bg-positive" />
                            Light & dark
                        </span>
                        <span className="flex items-center gap-1.5">
                            <span className="size-1.5 rounded-full bg-cloud" />
                            Accessible contrast
                        </span>
                        <span className="flex items-center gap-1.5">
                            <span className="size-1.5 rounded-full bg-shade-8" />
                            Zero runtime CSS-in-JS
                        </span>
                    </div>
                </div>

                <div className="relative hidden min-h-[280px] lg:block">
                    <div className="absolute top-1/2 right-0 w-[320px] -translate-y-1/2 rotate-[-1.5deg] rounded-xl border border-rule bg-surface p-2 shadow-popover">
                        <div className="flex items-center gap-1.5 px-2 py-1.5">
                            <span className="size-2 rounded-full bg-shade-5" />
                            <span className="size-2 rounded-full bg-shade-5" />
                            <span className="size-2 rounded-full bg-shade-5" />
                            <span className="ml-auto font-mono text-[10px] text-muted">cloud.laravel.com</span>
                        </div>
                        <div className="rounded-lg border border-rule bg-surface-raised p-4">
                            <div className="flex items-center justify-between gap-3">
                                <div className="flex min-w-0 items-center gap-2.5">
                                    <div className="grid size-8 shrink-0 place-items-center rounded-md bg-cloud-soft text-cloud">
                                        <CloudMark className="size-4" />
                                    </div>
                                    <div className="min-w-0">
                                        <p className="truncate text-xs font-semibold">acme-production</p>
                                        <p className="text-[10px] text-muted">us-east-1</p>
                                    </div>
                                </div>
                                <Badge tone="positive" dot>
                                    Healthy
                                </Badge>
                            </div>
                            <div className="mt-4 grid grid-cols-3 gap-2">
                                {[
                                    ['CPU', '24%'],
                                    ['Mem', '38%'],
                                    ['Apps', '3'],
                                ].map(([label, value]) => (
                                    <div
                                        key={label}
                                        className="rounded-md border border-rule bg-surface-sunken px-2 py-1.5"
                                    >
                                        <p className="text-[9px] text-muted">{label}</p>
                                        <p className="text-[11px] font-medium">{value}</p>
                                    </div>
                                ))}
                            </div>
                            <div className="mt-4">
                                <div className="flex justify-between text-[9px] text-muted">
                                    <span>Deploying main</span>
                                    <span className="font-mono">8f3c2a1</span>
                                </div>
                                <div className="mt-1 h-1 overflow-hidden rounded-full bg-shade-3">
                                    <div className="h-full w-2/3 rounded-full bg-cloud" />
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </section>
    );
}

function Section({
    id,
    title,
    description,
    children,
}: {
    id: string;
    title: string;
    description: string;
    children: ReactNode;
}) {
    return (
        <section id={id} className="scroll-mt-24">
            <div className="mb-6 border-b border-rule pb-4">
                <h2 className="text-title text-ink">{title}</h2>
                <p className="mt-1.5 max-w-2xl text-sm leading-6 text-body">{description}</p>
            </div>
            {children}
        </section>
    );
}

function SubHeading({ children, className }: { children: ReactNode; className?: string }) {
    return (
        <h3 className={cx('mb-3 font-mono text-[10px] tracking-[0.12em] text-muted uppercase', className)}>
            {children}
        </h3>
    );
}

function Row({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-2.5 sm:flex-row sm:items-center">
            <span className="w-24 shrink-0 font-mono text-[10px] tracking-[0.08em] text-muted uppercase">{label}</span>
            <div className="flex flex-wrap items-center gap-2">{children}</div>
        </div>
    );
}

function Principle({ title, body }: { title: string; body: string }) {
    return (
        <div className="rounded-lg border border-rule bg-surface-raised p-4">
            <p className="text-sm font-semibold">{title}</p>
            <p className="mt-1 text-[13px] leading-5 text-body">{body}</p>
        </div>
    );
}

function TokenCard({ label, value, meta }: { label: string; value: string; meta: string }) {
    return (
        <div className="rounded-lg border border-rule bg-surface-raised p-4">
            <p className="font-mono text-[10px] tracking-[0.08em] text-muted uppercase">{label}</p>
            <p className="mt-1 text-lg font-semibold tracking-[-0.02em]">{value}</p>
            <p className="mt-0.5 text-[11px] text-muted">{meta}</p>
        </div>
    );
}

function SwatchGrid({
    colors,
    columns = 'grid-cols-2 sm:grid-cols-4 lg:grid-cols-6',
}: {
    colors: Array<{ name: string; hex: string; className: string }>;
    columns?: string;
}) {
    return (
        <div className={cx('grid gap-3', columns)}>
            {colors.map((color) => (
                <div key={color.name}>
                    <div className={cx('h-14 rounded-lg border border-rule', color.className)} />
                    <p className="mt-2 font-mono text-[11px] text-ink">{color.name}</p>
                    <p className="font-mono text-[10px] text-muted">{color.hex}</p>
                </div>
            ))}
        </div>
    );
}

function TypeRow({ label, sample, className }: { label: string; sample: string; className?: string }) {
    return (
        <div className="flex flex-col gap-2 px-5 py-5 sm:flex-row sm:items-baseline sm:gap-6">
            <span className="w-44 shrink-0 font-mono text-[10px] tracking-[0.08em] text-muted uppercase">{label}</span>
            <p className={cx('min-w-0', className)}>{sample}</p>
        </div>
    );
}

function CloudMark({ className = 'size-5' }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" fill="none" aria-hidden="true" className={className}>
            <path
                d="M7.2 18.5a4.7 4.7 0 0 1-.55-9.37 5.9 5.9 0 0 1 11.1-1.35 4.95 4.95 0 0 1-.85 9.8l-.45.02H7.2Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinejoin="round"
            />
            <path
                d="M9.25 13.9a2.25 2.25 0 1 1 0-4.5 2.25 2.25 0 0 1 0 4.5Zm5.5 0a2.25 2.25 0 1 0 0-4.5 2.25 2.25 0 0 0 0 4.5Z"
                stroke="currentColor"
                strokeWidth="1.5"
            />
        </svg>
    );
}

function ArrowRightIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className={className}>
            <path
                d="M4 10h11m0 0-4-4m4 4-4 4"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

function PlusIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className={className}>
            <path d="M10 4.5v11M4.5 10h11" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" />
        </svg>
    );
}

function SearchIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className={className}>
            <path
                d="m16.5 16.5-3.4-3.4m1.4-4.1a5.5 5.5 0 1 1-11 0 5.5 5.5 0 0 1 11 0Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
        </svg>
    );
}

function SunIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className={className}>
            <path
                d="M10 2.5v1.25M10 16.25v1.25M2.5 10h1.25M16.25 10h1.25M4.7 4.7l.88.88M14.42 14.42l.88.88M15.3 4.7l-.88.88M5.58 14.42l-.88.88M13 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z"
                stroke="currentColor"
                strokeWidth="1.4"
                strokeLinecap="round"
            />
        </svg>
    );
}

function MoonIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 20 20" fill="none" aria-hidden="true" className={className}>
            <path
                d="M16.5 12.2A6.5 6.5 0 0 1 7.8 3.5a6.5 6.5 0 1 0 8.7 8.7Z"
                stroke="currentColor"
                strokeWidth="1.4"
                strokeLinejoin="round"
            />
        </svg>
    );
}
