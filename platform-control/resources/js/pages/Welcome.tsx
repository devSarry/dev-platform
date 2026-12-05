import { Link } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import laravel from '../../images/laravel.svg';
import sky from '../../images/sky.webp';
import { cx } from '../components/ui/cx';

interface Props {
    laravelVersion: string;
}

const docs = 'https://laravel.com/go/docs';

export default function Welcome({ laravelVersion }: Props) {
    const [terrainReady, setTerrainReady] = useState(false);

    return (
        <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-surface text-body">
            <Terrain onReadyChange={setTerrainReady} />

            <main
                aria-hidden={terrainReady}
                inert={terrainReady}
                className={cx(
                    'relative z-10 flex w-full max-w-2xl flex-col items-center px-6 text-center transition-opacity duration-700',
                    terrainReady ? 'pointer-events-none opacity-0' : 'opacity-100',
                )}
            >
                <img src={laravel} alt="Laravel" className="h-12 w-auto opacity-90" />

                <p className="mt-7 font-mono text-[11px] tracking-[0.18em] text-muted uppercase">
                    Laravel for Go · v{laravelVersion}
                </p>

                <h1 className="mt-3 text-display text-ink">Build something amazing.</h1>

                <p className="mt-4 max-w-lg text-[15px]/6 text-body">
                    A full-stack Go framework with Inertia, React, and Tailwind. Read the docs, or explore the
                    Cloud-inspired design system.
                </p>

                <div className="mt-8 flex flex-wrap items-center justify-center gap-2">
                    <a
                        href={docs}
                        target="_blank"
                        className="inline-flex h-10 items-center gap-2 rounded-md bg-shade-12 px-5 text-sm font-medium text-shade-1 shadow-field transition-colors hover:bg-shade-11"
                    >
                        Documentation
                        <span aria-hidden="true">→</span>
                    </a>
                    <Link
                        href="/style-guide"
                        className="inline-flex h-10 items-center gap-2 rounded-md border border-hairline bg-surface-raised px-5 text-sm font-medium text-ink shadow-field transition-colors hover:bg-surface-sunken"
                    >
                        Style guide
                    </Link>
                </div>
            </main>

            <footer className="absolute inset-x-0 bottom-6 z-10 flex items-center justify-center gap-4">
                <img
                    src={laravel}
                    alt="Laravel"
                    title={`Laravel for Go v${laravelVersion}`}
                    className="h-6 w-auto opacity-65"
                />
                <a
                    href={docs}
                    target="_blank"
                    className="text-[11px] font-medium text-body underline decoration-shade-8 underline-offset-4 transition hover:text-ink hover:decoration-shade-10"
                >
                    Documentation
                </a>
            </footer>
        </div>
    );
}

/** Draws the WebGPU terrain, keeping the sky image for browsers without WebGPU. */
function Terrain({ onReadyChange }: { onReadyChange: (ready: boolean) => void }) {
    const canvas = useRef<HTMLCanvasElement>(null);
    const [rendering, setRendering] = useState(false);

    useEffect(() => {
        let stop: (() => void) | undefined;
        let cancelled = false;

        const fail = () => {
            if (cancelled) return;
            setRendering(false);
            onReadyChange(false);
        };

        import('../welcome/terrain')
            .then(({ renderTerrain }) => renderTerrain(canvas.current!, fail))
            .then((dispose) => {
                if (cancelled) return dispose();
                stop = dispose;
                setRendering(true);
                onReadyChange(true);
            })
            .catch(fail);

        return () => {
            cancelled = true;
            stop?.();
        };
    }, [onReadyChange]);

    return (
        <>
            {!rendering && (
                <>
                    <div
                        className="absolute inset-0 bg-cover bg-top bg-no-repeat opacity-60"
                        style={{ backgroundImage: `url(${sky})` }}
                    />
                    <div className="absolute inset-0 bg-gradient-to-b from-white/20 via-white/45 to-surface" />
                </>
            )}
            <canvas ref={canvas} aria-hidden className="pointer-events-none absolute inset-0 size-full" />
        </>
    );
}
