import { ChartNoAxesCombined } from 'lucide-react';

export function MonitoringEmptyState() {
    return (
        <div className="relative min-h-[540px]">
            <div className="pointer-events-none select-none opacity-70 blur-[2px]">
                <div className="mb-5 h-3 w-44 rounded bg-zinc-100" />
                <div className="grid gap-4 xl:grid-cols-3">
                    <div className="h-[300px] rounded-xl border border-zinc-200 bg-white shadow-sm xl:col-span-2">
                        <div className="space-y-3 p-5">
                            <div className="h-2.5 w-24 rounded bg-zinc-100" />
                            <div className="h-2 w-16 rounded bg-zinc-50" />
                        </div>
                        <div className="px-5">
                            <div className="h-40 rounded-lg bg-gradient-to-b from-zinc-50 to-white" />
                        </div>
                    </div>
                    <div className="h-[300px] rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <div className="space-y-3 p-5">
                            <div className="h-2.5 w-16 rounded bg-zinc-100" />
                            <div className="mt-10 h-20 rounded-lg bg-zinc-50" />
                        </div>
                    </div>
                    <div className="h-[250px] rounded-xl border border-zinc-200 bg-white shadow-sm xl:col-span-2">
                        <div className="space-y-3 p-5">
                            <div className="h-2.5 w-20 rounded bg-zinc-100" />
                            <div className="mt-8 h-32 rounded-lg bg-zinc-50" />
                        </div>
                    </div>
                    <div className="h-[250px] rounded-xl border border-zinc-200 bg-white shadow-sm">
                        <div className="space-y-3 p-5">
                            <div className="h-2.5 w-16 rounded bg-zinc-100" />
                            <div className="mt-8 h-32 rounded-lg bg-zinc-50" />
                        </div>
                    </div>
                </div>
            </div>

            <div className="absolute inset-x-0 top-0 flex justify-center pt-24">
                <div className="max-w-sm px-6 text-center">
                    <ChartNoAxesCombined className="mx-auto size-6 text-zinc-400" strokeWidth={1.75} />
                    <h2 className="mt-3 text-[15px] font-medium text-zinc-900">Deploy to start monitoring</h2>
                    <p className="mt-1 text-[13px] leading-relaxed text-zinc-500">
                        Traffic and visitors show up here after your first successful deployment.
                    </p>
                </div>
            </div>
        </div>
    );
}
