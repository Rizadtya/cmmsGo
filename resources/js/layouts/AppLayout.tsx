import { router, usePage } from '@inertiajs/react';
import { type ReactNode, useCallback, useEffect, useRef, useState } from 'react';
import FlashToast from '@/components/FlashToast';
import MobileNav from '@/components/MobileNav';
import Sidebar from '@/components/Sidebar';
import Topbar from '@/components/Topbar';
import { cx, fadeIn, focusRing } from '@/components/ui/classes';

const sidebarStorageKey = 'cmms-sidebar-collapsed';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { component, props, url } = usePage();
    const technicianMobileNav = props.auth.user?.role === 'technician';
    // Pilot: only the work order detail fades in. Drop this check to cover every page.
    const fade = component === 'WorkOrders/Show';
    const [menuOpen, setMenuOpen] = useState(false);
    const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
    const menuButtonRef = useRef<HTMLButtonElement>(null);
    const closeMenu = useCallback(() => setMenuOpen(false), []);

    useEffect(() => router.on('navigate', closeMenu), [closeMenu]);

    useEffect(() => {
        try {
            const collapsed = window.localStorage.getItem(sidebarStorageKey) === 'true';
            document.documentElement.dataset.sidebar = collapsed ? 'collapsed' : 'expanded';
            setSidebarCollapsed(collapsed);
        } catch {
            document.documentElement.dataset.sidebar = 'expanded';
            // The rail still works for this page view when storage is unavailable.
        }
    }, []);

    useEffect(() => {
        const desktop = window.matchMedia('(min-width: 64rem)');
        const onBreakpointChange = (event: MediaQueryListEvent) => {
            if (event.matches) {
                closeMenu();
            }
        };
        desktop.addEventListener('change', onBreakpointChange);
        return () => desktop.removeEventListener('change', onBreakpointChange);
    }, [closeMenu]);

    const toggleSidebar = useCallback(() => {
        setSidebarCollapsed((current) => {
            const next = !current;
            document.documentElement.dataset.sidebar = next ? 'collapsed' : 'expanded';
            try {
                window.localStorage.setItem(sidebarStorageKey, String(next));
            } catch {
                // Keep the in-memory state when storage is unavailable.
            }
            return next;
        });
    }, []);

    return (
        <div className="min-h-dvh bg-canvas text-ink">
            <a
                href="#main-content"
                className={cx(
                    'sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-[60] focus:rounded-lg focus:bg-brand-700 focus:px-4 focus:py-3 focus:text-sm focus:font-medium focus:text-white focus:shadow-lg',
                    focusRing,
                )}
            >
                Lewati ke konten utama
            </a>
            <Sidebar
                open={menuOpen}
                onClose={closeMenu}
                returnFocusRef={menuButtonRef}
                collapsed={sidebarCollapsed}
                onToggleCollapse={toggleSidebar}
            />
            <div
                id="app-shell"
                className={cx(
                    'flex min-h-dvh min-w-0 flex-col transition-[padding] duration-200 ease-out motion-reduce:transition-none',
                    sidebarCollapsed ? 'lg:pl-20' : 'lg:pl-64',
                )}
            >
                <Topbar menuOpen={menuOpen} onMenuClick={() => setMenuOpen(true)} menuButtonRef={menuButtonRef} />
                <main
                    id="main-content"
                    tabIndex={-1}
                    className={cx(
                        'min-w-0 flex-1 focus:outline-none',
                        technicianMobileNav && 'pb-[calc(4rem+env(safe-area-inset-bottom))] lg:pb-0',
                    )}
                >
                    {/* Keyed by path, not query or data, so it fades for another record but never on a refresh. */}
                    <div
                        key={fade ? url.split('?')[0] : 'page'}
                        className={cx('mx-auto w-full max-w-7xl px-4 py-6 sm:px-6 lg:px-8', fade && fadeIn)}
                    >
                        {children}
                    </div>
                </main>
            </div>
            {technicianMobileNav && <MobileNav />}
            <FlashToast />
        </div>
    );
}
