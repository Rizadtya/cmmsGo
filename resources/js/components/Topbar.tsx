import { Link, usePage } from '@inertiajs/react';
import type { RefObject } from 'react';
import { buttonClass, cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import { label, roleLabels } from '@/lib/labels';

interface Props {
    menuOpen: boolean;
    onMenuClick: () => void;
    menuButtonRef: RefObject<HTMLButtonElement | null>;
}

export default function Topbar({ menuOpen, onMenuClick, menuButtonRef }: Props) {
    const { props } = usePage();
    const user = props.auth?.user;
    const appName = props.name;

    return (
        <header className="sticky top-0 z-30 flex h-16 shrink-0 items-center gap-3 border-b border-gray-200 bg-white px-4 sm:px-6 lg:px-8">
            <button
                ref={menuButtonRef}
                type="button"
                onClick={onMenuClick}
                aria-label="Buka menu navigasi"
                aria-expanded={menuOpen}
                aria-controls="sidebar-drawer"
                className={cx(
                    '-ml-2 inline-flex size-11 shrink-0 items-center justify-center rounded-md text-gray-600 hover:bg-gray-100 hover:text-gray-900 lg:hidden',
                    focusRing,
                )}
            >
                <Icon name="menu" size="lg" />
            </button>
            {/* The sidebar (and its brand) is hidden below lg, so the app name shows here instead. */}
            <Link
                href="/dashboard"
                className={cx('flex min-h-11 min-w-0 items-center gap-2 rounded-md pr-2 lg:hidden', focusRing)}
            >
                <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-gray-900 text-white">
                    <Icon name="wrench" size="sm" />
                </span>
                <span className="truncate text-base font-semibold text-gray-900">{appName || 'CMMS'}</span>
            </Link>
            <div className="ml-auto flex min-w-0 items-center gap-3 sm:gap-4">
                {user && (
                    <div className="hidden min-w-0 text-right sm:block">
                        <p className="truncate text-sm font-medium text-gray-900">{user.name}</p>
                        <p className="truncate text-xs text-gray-600">{label(roleLabels, user.role)}</p>
                    </div>
                )}
                {/* LinkButton's `size` prop collides with the HTML `size` attribute in InertiaLinkProps, so the same look comes from buttonClass. */}
                <Link
                    href="/logout"
                    method="post"
                    as="button"
                    className={buttonClass('secondary', 'sm', 'shrink-0 max-sm:min-h-11 max-sm:min-w-11 max-sm:px-0')}
                >
                    <Icon name="logout" size="sm" />
                    <span className="max-sm:sr-only">Keluar</span>
                </Link>
            </div>
        </header>
    );
}
