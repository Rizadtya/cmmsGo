import { Link, usePage } from '@inertiajs/react';
import type { RefObject } from 'react';
import UserMenu from '@/components/UserMenu';
import { cx, focusRing, iconButtonClass } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';

interface Props {
    menuOpen: boolean;
    onMenuClick: () => void;
    menuButtonRef: RefObject<HTMLButtonElement | null>;
}

const pageNames: Record<string, string> = {
    dashboard: 'Dashboard',
    'work-orders': 'Work Order',
    'maintenance-schedules': 'Preventive Maintenance',
    assets: 'Aset',
    locations: 'Lokasi',
    'spare-parts': 'Suku cadang',
    reports: 'Laporan',
    users: 'Pengguna',
    password: 'Ganti kata sandi',
};

function pageName(url: string): string {
    const path = url.split(/[?#]/)[0];
    if (path === '/work-orders/create') {
        return 'Buat laporan';
    }
    const segment = path.split('/').filter(Boolean)[0];
    return (segment && pageNames[segment]) || 'CMMS';
}

export default function Topbar({ menuOpen, onMenuClick, menuButtonRef }: Props) {
    const { props, url } = usePage();
    const path = url.split(/[?#]/)[0];
    const canCreateWorkOrder = props.auth?.can.create_work_orders === true && path !== '/work-orders/create';

    return (
        <header className="sticky top-0 z-30 flex h-16 shrink-0 items-center gap-2 border-b border-border bg-surface px-4 sm:gap-3 sm:px-6 lg:px-8">
            <button
                ref={menuButtonRef}
                type="button"
                onClick={onMenuClick}
                aria-label="Buka menu navigasi"
                aria-expanded={menuOpen}
                aria-controls="sidebar-drawer"
                className={cx(iconButtonClass, '-ml-2 size-11 lg:hidden')}
            >
                <Icon name="menu" size="lg" />
            </button>

            <Link
                href="/dashboard"
                aria-label={`${props.name || 'CMMS'} — Dashboard`}
                title={props.name || 'CMMS'}
                className={cx(
                    'flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand-700 text-white lg:hidden',
                    focusRing,
                )}
            >
                <Icon name="wrench" size="sm" />
            </Link>

            <div className="min-w-0">
                <p className="hidden text-xs font-medium text-muted sm:block">Halaman</p>
                <p className="truncate text-sm font-semibold text-ink sm:text-base">{pageName(url)}</p>
            </div>

            <div className="ml-auto flex shrink-0 items-center gap-1.5 sm:gap-2">
                {canCreateWorkOrder && (
                    <LinkButton
                        href="/work-orders/create"
                        size="sm"
                        leadingIcon={<Icon name="plus" size="sm" />}
                        className="min-h-11 min-w-11 px-2.5 sm:px-3"
                    >
                        <span className="hidden md:inline">Buat laporan</span>
                        <span className="sr-only md:hidden">Buat laporan</span>
                    </LinkButton>
                )}
                <UserMenu />
            </div>
        </header>
    );
}
