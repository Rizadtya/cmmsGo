import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import FlashToast from '@/components/FlashToast';
import Icon from '@/components/ui/Icon';

export default function GuestLayout({ children }: { children: ReactNode }) {
    const { name } = usePage().props;

    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-gray-50 px-4 py-12 text-gray-900">
            <div className="mb-8 flex items-center gap-3">
                <span className="flex size-10 items-center justify-center rounded-lg bg-brand-700 text-white">
                    <Icon name="wrench" />
                </span>
                <span className="text-xl font-semibold">{name || 'CMMS'}</span>
            </div>
            <main className="w-full max-w-sm rounded-lg border border-gray-200 bg-white p-6 shadow-sm sm:p-8">
                {children}
            </main>
            <FlashToast />
        </div>
    );
}
