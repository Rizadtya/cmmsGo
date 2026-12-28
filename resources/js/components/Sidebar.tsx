import { Link, usePage } from '@inertiajs/react';
import { type KeyboardEvent as ReactKeyboardEvent, type RefObject, useEffect, useRef } from 'react';
import { cx } from '@/components/ui/classes';
import Icon, { type IconName } from '@/components/ui/Icon';
import { formatNumber } from '@/lib/format';
import { initials } from '@/lib/initials';
import { label, roleLabels } from '@/lib/labels';

interface MenuBadge {
    count: number;
    label: string;
}

interface MenuItem {
    href: string;
    label: string;
    icon: IconName;
    badge?: MenuBadge;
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
    collapsed: boolean;
    onToggleCollapse: () => void;
}

const focusableSelector = 'a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])';
const sidebarFocus =
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-100 focus-visible:ring-offset-2 focus-visible:ring-offset-sidebar';
const sidebarButton = cx(
    'inline-flex min-h-10 items-center rounded-lg text-sidebar-muted transition-colors duration-150 hover:bg-white/10 hover:text-sidebar-ink motion-reduce:transition-none',
    sidebarFocus,
);

function isActive(url: string, href: string): boolean {
    const path = url.split(/[?#]/)[0];
    return path === href || path.startsWith(`${href}/`);
}

function menuBadge(count: number | undefined, description: string): MenuBadge | undefined {
    if (count === undefined || count <= 0) {
        return undefined;
    }
    return { count, label: `${formatNumber(count)} ${description}` };
}

export default function Sidebar({ open, onClose, returnFocusRef, collapsed, onToggleCollapse }: Props) {
    const { props } = usePage();
    const can = props.auth?.can;
    const user = props.auth?.user;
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
            if (returnFocusRef.current && returnFocusRef.current.getClientRects().length > 0) {
                returnFocusRef.current.focus();
            }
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

    const counts = props.navigation_counts;
    const operations: MenuItem[] = [{ href: '/dashboard', label: 'Dashboard', icon: 'dashboard' }];
    if (can?.view_work_orders === true) {
        operations.push({
            href: '/work-orders',
            label: 'Work Order',
            icon: 'wrench',
            badge: menuBadge(counts?.overdue_work_orders, 'work order terlambat'),
        });
    }
    if (can?.view_schedules === true) {
        operations.push({
            href: '/maintenance-schedules',
            label: 'Preventive Maintenance',
            icon: 'calendar',
            badge: menuBadge(counts?.maintenance_due_soon, 'jadwal PM aktif jatuh tempo dalam tujuh hari'),
        });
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
        masterData.push({
            href: '/spare-parts',
            label: 'Suku cadang',
            icon: 'inbox',
            badge: menuBadge(counts?.low_stock_spare_parts, 'suku cadang dengan stok rendah'),
        });
    }
    const sections: MenuSection[] = [
        { label: 'Operasional', items: operations },
        { label: 'Data master', items: masterData },
        { label: 'Administrasi', items: administration },
    ];
    const visibleSections = sections.filter((section) => section.items.length > 0);

    return (
        <>
            <aside
                id="desktop-sidebar"
                className={cx(
                    'hidden border-r border-sidebar-border bg-sidebar text-sidebar-ink transition-[width] duration-200 ease-out motion-reduce:transition-none lg:fixed lg:inset-y-0 lg:left-0 lg:flex lg:flex-col',
                    collapsed ? 'lg:w-20' : 'lg:w-64',
                )}
            >
                <div
                    className={cx(
                        'flex h-16 shrink-0 items-center border-b border-sidebar-border',
                        collapsed ? 'justify-center px-3' : 'px-4',
                    )}
                >
                    <Brand name={props.name} compact={collapsed} />
                </div>
                <Menu sections={visibleSections} collapsed={collapsed} idPrefix="desktop-menu" />
                <SidebarFooter
                    name={user?.name}
                    role={user ? label(roleLabels, user.role) : undefined}
                    collapsed={collapsed}
                    onToggleCollapse={onToggleCollapse}
                />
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
                        'absolute inset-0 size-full cursor-default bg-slate-950/65 transition-opacity duration-200 motion-reduce:transition-none',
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
                        'relative flex h-full w-72 max-w-[85vw] flex-col bg-sidebar text-sidebar-ink shadow-xl transition-transform duration-200 ease-out motion-reduce:transition-none',
                        open ? 'translate-x-0' : '-translate-x-full',
                    )}
                >
                    <div className="flex h-16 shrink-0 items-center justify-between gap-2 border-b border-sidebar-border pr-2 pl-4">
                        <Brand name={props.name} />
                        <button
                            ref={closeButtonRef}
                            type="button"
                            onClick={onClose}
                            aria-label="Tutup menu"
                            className={cx(sidebarButton, 'size-11 justify-center')}
                        >
                            <Icon name="x" />
                        </button>
                    </div>
                    <Menu sections={visibleSections} idPrefix="mobile-menu" onSelect={onClose} />
                    <SidebarFooter name={user?.name} role={user ? label(roleLabels, user.role) : undefined} />
                </div>
            </div>
        </>
    );
}

function Brand({ name, compact = false }: { name: string; compact?: boolean }) {
    const appName = name || 'CMMS';
    return (
        <Link
            href="/dashboard"
            aria-label={compact ? `${appName} — Dashboard` : undefined}
            title={compact ? appName : undefined}
            className={cx(
                'sidebar-brand flex min-h-11 min-w-0 items-center gap-2.5 rounded-lg',
                compact ? 'justify-center' : 'pr-2',
                sidebarFocus,
            )}
        >
            <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-brand-100 text-brand-900">
                <Icon name="wrench" size="sm" />
            </span>
            <span
                className={cx(
                    'sidebar-brand-label',
                    compact ? 'sr-only' : 'truncate text-base font-semibold text-sidebar-ink',
                )}
            >
                {appName}
            </span>
        </Link>
    );
}

function Menu({
    sections,
    collapsed = false,
    idPrefix,
    onSelect,
}: {
    sections: MenuSection[];
    collapsed?: boolean;
    idPrefix: string;
    onSelect?: () => void;
}) {
    const { url } = usePage();

    return (
        <nav
            aria-label="Menu utama"
            className={cx('sidebar-menu flex-1 overflow-y-auto py-4', collapsed ? 'px-2' : 'px-3')}
        >
            <div className="flex flex-col gap-5">
                {sections.map((section) => {
                    const headingId = `${idPrefix}-${section.label.toLowerCase().replace(/\s+/g, '-')}`;
                    return (
                        <div key={section.label}>
                            <p
                                id={headingId}
                                className={cx(
                                    'sidebar-section-label',
                                    collapsed
                                        ? 'sr-only'
                                        : 'px-3 pb-2 text-xs font-semibold tracking-wide text-sidebar-muted uppercase',
                                )}
                            >
                                {section.label}
                            </p>
                            <ul aria-labelledby={headingId} className="flex flex-col gap-1">
                                {section.items.map((item) => {
                                    const active = isActive(url, item.href);
                                    return (
                                        <li key={item.href}>
                                            <Link
                                                href={item.href}
                                                onClick={onSelect}
                                                aria-current={active ? 'page' : undefined}
                                                aria-label={
                                                    item.badge ? `${item.label}, ${item.badge.label}` : undefined
                                                }
                                                title={
                                                    collapsed
                                                        ? item.badge
                                                            ? `${item.label} · ${item.badge.label}`
                                                            : item.label
                                                        : undefined
                                                }
                                                className={cx(
                                                    'sidebar-nav-link relative flex min-h-11 items-center rounded-lg text-sm font-medium transition-colors duration-150 motion-reduce:transition-none lg:min-h-10',
                                                    collapsed ? 'justify-center px-2' : 'gap-3 px-3',
                                                    sidebarFocus,
                                                    active
                                                        ? 'bg-selected text-selected-ink shadow-sm'
                                                        : 'text-sidebar-muted hover:bg-white/10 hover:text-sidebar-ink',
                                                )}
                                            >
                                                {active && !collapsed && (
                                                    <span
                                                        aria-hidden="true"
                                                        className="sidebar-active-marker absolute inset-y-2 left-0 w-1 rounded-r bg-brand-700"
                                                    />
                                                )}
                                                <Icon
                                                    name={item.icon}
                                                    className={active ? 'text-selected-ink' : 'text-sidebar-muted'}
                                                />
                                                <span
                                                    className={cx(
                                                        'sidebar-nav-label',
                                                        collapsed ? 'sr-only' : 'truncate',
                                                    )}
                                                >
                                                    {item.label}
                                                </span>
                                                {item.badge && (
                                                    <span
                                                        aria-hidden="true"
                                                        className={cx(
                                                            'inline-flex min-w-5 items-center justify-center rounded-full bg-red-600 px-1.5 py-0.5 text-[0.6875rem] leading-none font-semibold text-white tabular-nums dark:bg-red-500 dark:text-gray-950',
                                                            collapsed ? 'absolute top-1 right-1 px-1' : 'ml-auto',
                                                        )}
                                                    >
                                                        {item.badge.count > 99 ? '99+' : formatNumber(item.badge.count)}
                                                    </span>
                                                )}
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

function SidebarFooter({
    name,
    role,
    collapsed = false,
    onToggleCollapse,
}: {
    name?: string;
    role?: string;
    collapsed?: boolean;
    onToggleCollapse?: () => void;
}) {
    return (
        <div className={cx('sidebar-footer shrink-0 border-t border-sidebar-border p-3', collapsed && 'px-2')}>
            {name && role && (
                <div
                    title={collapsed ? `${name} · ${role}` : undefined}
                    className={cx(
                        'sidebar-profile flex min-w-0 items-center',
                        collapsed ? 'justify-center' : 'gap-3 px-2 py-2',
                    )}
                >
                    <span
                        aria-hidden="true"
                        className="flex size-9 shrink-0 items-center justify-center rounded-full bg-white/10 text-sm font-semibold text-sidebar-ink"
                    >
                        {initials(name)}
                    </span>
                    <span className={cx('sidebar-profile-copy', collapsed ? 'sr-only' : 'min-w-0')}>
                        <span className="block truncate text-sm font-medium text-sidebar-ink">{name}</span>
                        <span className="block truncate text-xs text-sidebar-muted">{role}</span>
                    </span>
                </div>
            )}
            {onToggleCollapse && (
                <button
                    type="button"
                    onClick={onToggleCollapse}
                    aria-controls="desktop-sidebar"
                    aria-expanded={!collapsed}
                    aria-label={collapsed ? 'Perluas sidebar' : 'Ciutkan sidebar'}
                    title={collapsed ? 'Perluas sidebar' : 'Ciutkan sidebar'}
                    className={cx(
                        sidebarButton,
                        'sidebar-collapse-button mt-2 w-full',
                        collapsed ? 'justify-center px-2' : 'gap-3 px-3',
                    )}
                >
                    <Icon name={collapsed ? 'chevron-right' : 'chevron-left'} size="sm" />
                    <span className={cx('sidebar-collapse-label', collapsed && 'sr-only')}>Ciutkan sidebar</span>
                </button>
            )}
        </div>
    );
}
