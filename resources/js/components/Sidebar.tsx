import { Link, usePage } from '@inertiajs/react';
import { type KeyboardEvent as ReactKeyboardEvent, type RefObject, useEffect, useRef } from 'react';
import { cx, focusRing } from '@/components/ui/classes';
import Icon, { type IconName } from '@/components/ui/Icon';

interface MenuItem {
    href: string;
    label: string;
    icon: IconName;
}

interface MenuSection {
    label: string;
    items: MenuItem[];
}

interface Props {
    open: boolean;
    onClose: () => void;
    /** The button that opened the drawer; focus goes back to it when the drawer closes. */
    returnFocusRef: RefObject<HTMLButtonElement | null>;
}

const focusableSelector = 'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])';

function isActive(url: string, href: string): boolean {
    const path = url.split(/[?#]/)[0];
    return path === href || path.startsWith(`${href}/`);
}

export default function Sidebar({ open, onClose, returnFocusRef }: Props) {
    const { props } = usePage();
    const can = props.auth?.can;
    const panelRef = useRef<HTMLDivElement>(null);
    const closeButtonRef = useRef<HTMLButtonElement>(null);
    const wasOpen = useRef(false);

    useEffect(() => {
        if (open) {
            wasOpen.current = true;
            closeButtonRef.current?.focus();
            const previousOverflow = document.body.style.overflow;
            document.body.style.overflow = 'hidden';
            const onKeyDown = (event: KeyboardEvent) => {
                if (event.key === 'Escape') {
                    onClose();
                }
            };
            document.addEventListener('keydown', onKeyDown);
            return () => {
                document.body.style.overflow = previousOverflow;
                document.removeEventListener('keydown', onKeyDown);
            };
        }
        if (wasOpen.current) {
            wasOpen.current = false;
            returnFocusRef.current?.focus();
        }
    }, [open, onClose, returnFocusRef]);

    const trapFocus = (event: ReactKeyboardEvent<HTMLDivElement>) => {
        if (event.key !== 'Tab' || !panelRef.current) {
            return;
        }
        const focusable = Array.from(panelRef.current.querySelectorAll<HTMLElement>(focusableSelector));
        if (focusable.length === 0) {
            return;
        }
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (event.shiftKey && document.activeElement === first) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && document.activeElement === last) {
            event.preventDefault();
            first.focus();
        }
    };

    const operations: MenuItem[] = [{ href: '/dashboard', label: 'Dashboard', icon: 'dashboard' }];
    if (can?.view_work_orders === true) {
        operations.push({ href: '/work-orders', label: 'Work Order', icon: 'wrench' });
    }
    if (can?.view_schedules === true) {
        operations.push({ href: '/maintenance-schedules', label: 'Preventive Maintenance', icon: 'calendar' });
    }
    const administration: MenuItem[] = [];
    if (can?.view_reports === true) {
        administration.push({ href: '/reports', label: 'Laporan', icon: 'chart' });
    }
    if (can?.manage_users === true) {
        administration.push({ href: '/users', label: 'Pengguna', icon: 'users' });
    }
    const masterData: MenuItem[] = [
        { href: '/assets', label: 'Aset', icon: 'cube' },
        { href: '/locations', label: 'Lokasi', icon: 'map-pin' },
    ];
    if (can?.view_spare_parts === true) {
        masterData.push({ href: '/spare-parts', label: 'Suku cadang', icon: 'inbox' });
    }
    const sections: MenuSection[] = [
        { label: 'Operasional', items: operations },
        { label: 'Data master', items: masterData },
        { label: 'Administrasi', items: administration },
    ];
    const visibleSections = sections.filter((section) => section.items.length > 0);

    return (
        <>
            <aside className="hidden border-r border-gray-200 bg-white lg:fixed lg:inset-y-0 lg:left-0 lg:flex lg:w-64 lg:flex-col">
                <div className="flex h-16 shrink-0 items-center border-b border-gray-200 px-4">
                    <Brand name={props.name} />
                </div>
                <Menu sections={visibleSections} />
            </aside>

            <div
                className={cx(
                    'fixed inset-0 z-40 transition-[visibility] duration-200 lg:hidden motion-reduce:transition-none',
                    open ? 'visible' : 'invisible',
                )}
                inert={!open}
            >
                <button
                    type="button"
                    aria-hidden="true"
                    tabIndex={-1}
                    onClick={onClose}
                    className={cx(
                        'absolute inset-0 size-full cursor-default bg-gray-900/50 transition-opacity duration-200 motion-reduce:transition-none',
                        open ? 'opacity-100' : 'opacity-0',
                    )}
                />
                <div
                    ref={panelRef}
                    id="sidebar-drawer"
                    role="dialog"
                    aria-modal="true"
                    aria-label="Menu navigasi"
                    onKeyDown={trapFocus}
                    className={cx(
                        'relative flex h-full w-72 max-w-[85vw] flex-col bg-white shadow-xl transition-transform duration-200 ease-out motion-reduce:transition-none',
                        open ? 'translate-x-0' : '-translate-x-full',
                    )}
                >
                    <div className="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-gray-200 pr-2 pl-4">
                        <Brand name={props.name} />
                        <button
                            ref={closeButtonRef}
                            type="button"
                            onClick={onClose}
                            aria-label="Tutup menu"
                            className={cx(
                                'inline-flex size-11 shrink-0 items-center justify-center rounded-md text-gray-600 hover:bg-gray-100 hover:text-gray-900',
                                focusRing,
                            )}
                        >
                            <Icon name="x" />
                        </button>
                    </div>
                    <Menu sections={visibleSections} onSelect={onClose} />
                </div>
            </div>
        </>
    );
}

function Brand({ name }: { name: string }) {
    return (
        <Link href="/dashboard" className={cx('flex min-h-11 min-w-0 items-center gap-2.5 rounded-md pr-2', focusRing)}>
            <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-gray-900 text-white">
                <Icon name="wrench" size="sm" />
            </span>
            <span className="truncate text-base font-semibold text-gray-900">{name || 'CMMS'}</span>
        </Link>
    );
}

function Menu({ sections, onSelect }: { sections: MenuSection[]; onSelect?: () => void }) {
    const { url } = usePage();

    return (
        <nav aria-label="Menu utama" className="flex-1 overflow-y-auto px-3 py-4">
            <div className="flex flex-col gap-6">
                {sections.map((section) => {
                    const headingId = `menu-${section.label.toLowerCase().replace(/\s+/g, '-')}`;
                    return (
                        <div key={section.label}>
                            <p
                                id={headingId}
                                className="px-3 pb-2 text-xs font-semibold tracking-wide text-gray-500 uppercase"
                            >
                                {section.label}
                            </p>
                            <ul aria-labelledby={headingId} className="flex flex-col gap-0.5">
                                {section.items.map((item) => {
                                    const active = isActive(url, item.href);
                                    return (
                                        <li key={item.href}>
                                            <Link
                                                href={item.href}
                                                onClick={onSelect}
                                                aria-current={active ? 'page' : undefined}
                                                className={cx(
                                                    'relative flex min-h-11 items-center gap-3 rounded-md px-3 text-sm lg:min-h-10',
                                                    focusRing,
                                                    // Same weight for active and idle so long labels such as
                                                    // "Preventive Maintenance" are not cut off when selected.
                                                    'font-medium',
                                                    active
                                                        ? 'bg-gray-100 text-gray-900'
                                                        : 'text-gray-700 hover:bg-gray-50 hover:text-gray-900',
                                                )}
                                            >
                                                {active && (
                                                    <span
                                                        aria-hidden="true"
                                                        className="absolute inset-y-2 left-0 w-1 rounded-r bg-gray-900"
                                                    />
                                                )}
                                                <Icon
                                                    name={item.icon}
                                                    className={active ? 'text-gray-900' : 'text-gray-500'}
                                                />
                                                <span className="truncate">{item.label}</span>
                                            </Link>
                                        </li>
                                    );
                                })}
                            </ul>
                        </div>
                    );
                })}
            </div>
        </nav>
    );
}
