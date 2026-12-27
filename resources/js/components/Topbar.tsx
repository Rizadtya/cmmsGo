import { Link, router, usePage } from '@inertiajs/react';
import { type RefObject, useState } from 'react';
import Button from '@/components/ui/Button';
import { cx, focusRing, iconButtonClass } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import LinkButton from '@/components/ui/LinkButton';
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
    const [loggingOut, setLoggingOut] = useState(false);

    return (
        <header className="sticky top-0 z-30 flex h-16 shrink-0 items-center gap-3 border-b border-gray-200 bg-white px-4 sm:px-6 lg:px-8">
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
            {/* The sidebar (and its brand) is hidden below lg, so the app name shows here instead. */}
            <Link
                href="/dashboard"
                className={cx('flex min-h-11 min-w-0 items-center gap-2 rounded-md pr-2 lg:hidden', focusRing)}
            >
                <span className="flex size-8 shrink-0 items-center justify-center rounded-md bg-brand-700 text-white">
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
                <LinkButton
                    href="/password"
                    variant="secondary"
                    size="sm"
                    leadingIcon={<Icon name="lock" size="sm" />}
                    className="shrink-0 max-sm:min-h-11 max-sm:min-w-11 max-sm:px-0"
                >
                    <span className="max-sm:sr-only">Ganti kata sandi</span>
                </LinkButton>
                <Button
                    variant="secondary"
                    size="sm"
                    loading={loggingOut}
                    leadingIcon={<Icon name="logout" size="sm" />}
                    onClick={() =>
                        router.post(
                            '/logout',
                            {},
                            { onStart: () => setLoggingOut(true), onFinish: () => setLoggingOut(false) },
                        )
                    }
                    className="shrink-0 max-sm:min-h-11 max-sm:min-w-11 max-sm:px-0"
                >
                    <span className="max-sm:sr-only">Keluar</span>
                </Button>
            </div>
        </header>
    );
}
