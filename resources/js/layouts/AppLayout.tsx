import { router, usePage } from '@inertiajs/react';
import { type ReactNode, useCallback, useEffect, useRef, useState } from 'react';
import FlashToast from '@/components/FlashToast';
import Sidebar from '@/components/Sidebar';
import Topbar from '@/components/Topbar';
import { cx, fadeIn, focusRing } from '@/components/ui/classes';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { component, url } = usePage();
    // Pilot: only the work order detail fades in. Drop this check to cover every page.
    const fade = component === 'WorkOrders/Show';
    const [menuOpen, setMenuOpen] = useState(false);
    const menuButtonRef = useRef<HTMLButtonElement>(null);
    const closeMenu = useCallback(() => setMenuOpen(false), []);

    useEffect(() => router.on('navigate', closeMenu), [closeMenu]);

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <a
                href="#main-content"
                className={cx(
                    'sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-[60] focus:rounded-md focus:bg-brand-700 focus:px-4 focus:py-3 focus:text-sm focus:font-medium focus:text-white focus:shadow-lg',
                    focusRing,
                )}
            >
                Lewati ke konten utama
            </a>
            <Sidebar open={menuOpen} onClose={closeMenu} returnFocusRef={menuButtonRef} />
            <div className="flex min-h-screen min-w-0 flex-col lg:pl-64">
                <Topbar menuOpen={menuOpen} onMenuClick={() => setMenuOpen(true)} menuButtonRef={menuButtonRef} />
                <main id="main-content" tabIndex={-1} className="min-w-0 flex-1 focus:outline-none">
                    {/* Keyed by path, not query or data, so it fades for another record but never on a refresh. */}
                    <div
                        key={fade ? url.split('?')[0] : 'page'}
                        className={cx('mx-auto w-full max-w-7xl px-4 py-6 sm:px-6 lg:px-8', fade && fadeIn)}
                    >
                        {children}
                    </div>
                </main>
            </div>
            <FlashToast />
        </div>
    );
}
