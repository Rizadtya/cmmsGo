import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import FlashToast from '@/components/FlashToast';
import Icon from '@/components/ui/Icon';

export default function GuestLayout({ children }: { children: ReactNode }) {
    const { name } = usePage().props;
    const appName = name || 'CMMS';

    return (
        <div className="grid min-h-dvh bg-canvas text-ink lg:grid-cols-[minmax(0,1.05fr)_minmax(28rem,0.95fr)]">
            <aside className="relative hidden min-h-dvh overflow-hidden bg-sidebar p-10 text-sidebar-ink lg:flex lg:flex-col lg:justify-between xl:p-14">
                <Blueprint />
                <div className="relative z-10 flex items-center gap-3">
                    <span className="flex size-11 items-center justify-center rounded-xl bg-brand-100 text-brand-900">
                        <Icon name="wrench" />
                    </span>
                    <span className="text-xl font-semibold tracking-tight">{appName}</span>
                </div>

                <div className="relative z-10 max-w-xl py-16">
                    <p className="text-sm font-semibold tracking-[0.18em] text-brand-200 uppercase">
                        Maintenance workspace
                    </p>
                    <h1 className="mt-4 max-w-lg text-4xl leading-tight font-semibold tracking-tight text-white xl:text-5xl">
                        Perawatan aset yang lebih terarah.
                    </h1>
                    <p className="mt-5 max-w-lg text-base leading-7 text-sidebar-muted">
                        Pantau aset, work order, dan jadwal preventive maintenance dalam satu ruang kerja operasional.
                    </p>
                </div>

                <p className="relative z-10 text-sm text-sidebar-muted">Aset terawat. Operasi tetap berjalan.</p>
            </aside>

            <section className="flex min-h-dvh items-center justify-center px-4 py-8 sm:px-8 lg:px-12">
                <div className="w-full max-w-md">
                    <div className="mb-7 flex items-center justify-center gap-3 lg:hidden">
                        <span className="flex size-10 items-center justify-center rounded-xl bg-brand-700 text-white">
                            <Icon name="wrench" />
                        </span>
                        <span className="text-xl font-semibold tracking-tight">{appName}</span>
                    </div>
                    <main className="rounded-xl border border-border bg-surface p-6 shadow-sm sm:p-8">{children}</main>
                </div>
            </section>
            <FlashToast />
        </div>
    );
}

function Blueprint() {
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 800 900"
            preserveAspectRatio="xMidYMid slice"
            className="absolute inset-0 size-full text-brand-200"
        >
            <defs>
                <pattern id="blueprint-grid" width="32" height="32" patternUnits="userSpaceOnUse">
                    <path d="M32 0H0V32" fill="none" stroke="currentColor" strokeWidth="0.75" opacity="0.12" />
                </pattern>
            </defs>
            <rect width="800" height="900" fill="url(#blueprint-grid)" />
            <g fill="none" stroke="currentColor" strokeWidth="2" opacity="0.2">
                <path d="M72 176H510V526H72zM134 236h136v118H134zM316 236h132v220H316z" />
                <path d="M72 404h244M270 176v350M448 306h62M134 354v50M384 236v-60" />
                <circle cx="586" cy="624" r="112" />
                <circle cx="586" cy="624" r="58" />
                <path d="M586 472v52M586 724v52M434 624h52M686 624h52M478 516l38 38M656 694l38 38M478 732l38-38M656 554l38-38" />
                <path strokeDasharray="10 10" d="M44 136h520M548 88v434M410 806h344" />
            </g>
            <g fill="currentColor" opacity="0.3">
                <circle cx="72" cy="176" r="4" />
                <circle cx="510" cy="526" r="4" />
                <circle cx="586" cy="624" r="5" />
            </g>
        </svg>
    );
}
