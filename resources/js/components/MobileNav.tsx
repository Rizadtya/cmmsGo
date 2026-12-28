import { Link, usePage } from '@inertiajs/react';
import { cx, focusRing } from '@/components/ui/classes';
import Icon, { type IconName } from '@/components/ui/Icon';

interface Item {
    href: string;
    label: string;
    icon: IconName;
}

function isActive(url: string, href: string): boolean {
    const path = url.split(/[?#]/)[0];
    return path === href || (href !== '/dashboard' && path.startsWith(`${href}/`));
}

export default function MobileNav() {
    const { props, url } = usePage();
    const user = props.auth.user;
    if (user?.role !== 'technician') {
        return null;
    }

    const items: Item[] = [{ href: '/dashboard', label: 'Dashboard', icon: 'dashboard' }];
    if (props.auth.can.view_work_orders) {
        items.push({ href: '/work-orders', label: 'Work Order', icon: 'wrench' });
    }
    if (props.auth.can.view_schedules) {
        items.push({ href: '/maintenance-schedules', label: 'Jadwal PM', icon: 'calendar' });
    }
    items.push({ href: '/password', label: 'Akun', icon: 'lock' });

    return (
        <nav
            aria-label="Navigasi teknisi"
            className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-surface/95 shadow-[0_-4px_18px_rgb(15_23_42/0.08)] backdrop-blur lg:hidden"
        >
            <ul
                className="grid min-h-16 items-stretch pb-[env(safe-area-inset-bottom)]"
                style={{ gridTemplateColumns: `repeat(${items.length}, minmax(0, 1fr))` }}
            >
                {items.map((item) => {
                    const active = isActive(url, item.href);
                    return (
                        <li key={item.href} className="min-w-0">
                            <Link
                                href={item.href}
                                aria-current={active ? 'page' : undefined}
                                className={cx(
                                    'flex min-h-16 min-w-0 flex-col items-center justify-center gap-1 rounded-lg px-1 py-2 text-[0.6875rem] leading-tight font-medium transition-colors motion-reduce:transition-none',
                                    focusRing,
                                    active ? 'text-brand-700 dark:text-brand-200' : 'text-muted hover:text-ink',
                                )}
                            >
                                <Icon name={item.icon} className={active ? 'text-brand-700 dark:text-brand-200' : ''} />
                                <span className="max-w-full truncate">{item.label}</span>
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
