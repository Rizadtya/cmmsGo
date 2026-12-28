import { Link, router, usePage } from '@inertiajs/react';
import { type KeyboardEvent as ReactKeyboardEvent, useEffect, useId, useRef, useState } from 'react';
import { cx, focusRing } from '@/components/ui/classes';
import Icon from '@/components/ui/Icon';
import Spinner from '@/components/ui/Spinner';
import { initials } from '@/lib/initials';
import { label, roleLabels } from '@/lib/labels';
import { getTableDensity, setTableDensity, subscribeToTableDensity, type TableDensity } from '@/lib/tableDensity';
import { getThemePreference, setThemePreference, subscribeToTheme, type ThemePreference } from '@/lib/theme';

const menuItemClass = cx(
    'flex min-h-10 w-full items-center gap-3 rounded-md px-3 text-left text-sm font-medium text-ink',
    'hover:bg-subtle disabled:cursor-wait disabled:opacity-60',
    focusRing,
);

const themeOptions: { value: ThemePreference; label: string }[] = [
    { value: 'light', label: 'Terang' },
    { value: 'dark', label: 'Gelap' },
    { value: 'system', label: 'Sistem' },
];

const densityOptions: { value: TableDensity; label: string }[] = [
    { value: 'comfortable', label: 'Nyaman' },
    { value: 'compact', label: 'Ringkas' },
];

export default function UserMenu() {
    const user = usePage().props.auth?.user;
    const [open, setOpen] = useState(false);
    const [loggingOut, setLoggingOut] = useState(false);
    const [theme, setTheme] = useState<ThemePreference>('system');
    const [density, setDensity] = useState<TableDensity>('comfortable');
    const rootRef = useRef<HTMLDivElement>(null);
    const triggerRef = useRef<HTMLButtonElement>(null);
    const menuRef = useRef<HTMLDivElement>(null);
    const focusEdge = useRef<'first' | 'last'>('first');
    const menuId = useId();
    const themeLabelId = `${menuId}-theme`;
    const densityLabelId = `${menuId}-density`;

    useEffect(() => {
        const sync = () => setTheme(getThemePreference());
        sync();
        return subscribeToTheme(sync);
    }, []);

    useEffect(() => {
        const sync = () => setDensity(getTableDensity());
        sync();
        return subscribeToTableDensity(sync);
    }, []);

    useEffect(() => {
        if (!open) {
            return;
        }

        const items = menuItems(menuRef.current);
        items[focusEdge.current === 'last' ? items.length - 1 : 0]?.focus();

        const onPointerDown = (event: PointerEvent) => {
            if (!rootRef.current?.contains(event.target as Node)) {
                setOpen(false);
            }
        };
        document.addEventListener('pointerdown', onPointerDown);
        return () => document.removeEventListener('pointerdown', onPointerDown);
    }, [open]);

    useEffect(() => router.on('navigate', () => setOpen(false)), []);

    if (!user) {
        return null;
    }

    const closeAndRestoreFocus = () => {
        setOpen(false);
        triggerRef.current?.focus();
    };

    const onMenuKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
        if (event.key === 'Escape') {
            event.preventDefault();
            closeAndRestoreFocus();
            return;
        }
        if (event.key === 'Tab') {
            setOpen(false);
            return;
        }
        if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) {
            return;
        }

        event.preventDefault();
        const items = menuItems(menuRef.current);
        if (items.length === 0) {
            return;
        }
        const current = items.indexOf(document.activeElement as HTMLElement);
        if (event.key === 'Home') {
            items[0]?.focus();
        } else if (event.key === 'End') {
            items[items.length - 1]?.focus();
        } else if (event.key === 'ArrowDown') {
            items[(current + 1 + items.length) % items.length]?.focus();
        } else {
            items[(current - 1 + items.length) % items.length]?.focus();
        }
    };

    const openFromKeyboard = (edge: 'first' | 'last') => {
        focusEdge.current = edge;
        setOpen(true);
    };

    return (
        <div ref={rootRef} className="relative shrink-0">
            <button
                ref={triggerRef}
                type="button"
                aria-label={`${open ? 'Tutup' : 'Buka'} menu pengguna untuk ${user.name}`}
                aria-haspopup="menu"
                aria-expanded={open}
                aria-controls={menuId}
                onClick={() => {
                    focusEdge.current = 'first';
                    setOpen((current) => !current);
                }}
                onKeyDown={(event) => {
                    if (event.key === 'ArrowDown') {
                        event.preventDefault();
                        openFromKeyboard('first');
                    } else if (event.key === 'ArrowUp') {
                        event.preventDefault();
                        openFromKeyboard('last');
                    }
                }}
                className={cx(
                    'flex min-h-11 items-center gap-2 rounded-lg px-1.5 text-ink transition-colors duration-150 hover:bg-subtle motion-reduce:transition-none sm:pr-2',
                    focusRing,
                )}
            >
                <span
                    aria-hidden="true"
                    className="flex size-8 items-center justify-center rounded-full bg-brand-100 text-sm font-semibold text-brand-900 dark:bg-brand-900 dark:text-brand-100"
                >
                    {initials(user.name)}
                </span>
                <span className="hidden min-w-0 text-left xl:block">
                    <span className="block max-w-36 truncate text-sm font-medium">{user.name}</span>
                    <span className="block text-xs text-muted">{label(roleLabels, user.role)}</span>
                </span>
                <Icon
                    name="chevron-down"
                    size="sm"
                    className={cx(
                        'hidden text-muted transition-transform duration-150 motion-reduce:transition-none sm:block',
                        open && 'rotate-180',
                    )}
                />
            </button>

            {open && (
                <div
                    ref={menuRef}
                    id={menuId}
                    role="menu"
                    aria-label="Menu pengguna"
                    onKeyDown={onMenuKeyDown}
                    className="absolute top-[calc(100%+0.5rem)] right-0 z-50 w-72 rounded-xl border border-border bg-surface p-2 text-ink shadow-xl motion-safe:animate-fade-in"
                >
                    <div role="none" className="border-b border-border px-3 py-2.5">
                        <p className="truncate text-sm font-semibold">{user.name}</p>
                        <p className="truncate text-xs text-muted">{user.email}</p>
                        <p className="mt-1 text-xs font-medium text-brand dark:text-brand-200">
                            {label(roleLabels, user.role)}
                        </p>
                    </div>

                    <div role="group" aria-labelledby={themeLabelId} className="border-b border-border py-2">
                        <p
                            id={themeLabelId}
                            role="none"
                            className="px-3 pb-1 text-xs font-semibold tracking-wide text-muted uppercase"
                        >
                            Tema
                        </p>
                        {themeOptions.map((option) => (
                            <button
                                key={option.value}
                                type="button"
                                role="menuitemradio"
                                aria-checked={theme === option.value}
                                onClick={() => setThemePreference(option.value)}
                                className={cx(menuItemClass, theme === option.value && 'bg-selected text-selected-ink')}
                            >
                                <span className="flex size-4 items-center justify-center">
                                    {theme === option.value && <Icon name="check" size="sm" />}
                                </span>
                                {option.label}
                            </button>
                        ))}
                    </div>

                    <div role="group" aria-labelledby={densityLabelId} className="border-b border-border py-2">
                        <p
                            id={densityLabelId}
                            role="none"
                            className="px-3 pb-1 text-xs font-semibold tracking-wide text-muted uppercase"
                        >
                            Kepadatan tabel
                        </p>
                        <p role="none" className="px-3 pb-1.5 text-xs text-muted">
                            Berlaku pada tabel desktop.
                        </p>
                        {densityOptions.map((option) => (
                            <button
                                key={option.value}
                                type="button"
                                role="menuitemradio"
                                aria-checked={density === option.value}
                                onClick={() => setTableDensity(option.value)}
                                className={cx(
                                    menuItemClass,
                                    density === option.value && 'bg-selected text-selected-ink',
                                )}
                            >
                                <span className="flex size-4 items-center justify-center">
                                    {density === option.value && <Icon name="check" size="sm" />}
                                </span>
                                {option.label}
                            </button>
                        ))}
                    </div>

                    <div role="none" className="pt-2">
                        <Link href="/password" role="menuitem" onClick={() => setOpen(false)} className={menuItemClass}>
                            <Icon name="lock" size="sm" className="text-muted" />
                            Ganti kata sandi
                        </Link>
                        <button
                            type="button"
                            role="menuitem"
                            disabled={loggingOut}
                            aria-busy={loggingOut || undefined}
                            onClick={() =>
                                router.post(
                                    '/logout',
                                    {},
                                    {
                                        onStart: () => setLoggingOut(true),
                                        onFinish: () => setLoggingOut(false),
                                    },
                                )
                            }
                            className={menuItemClass}
                        >
                            {loggingOut ? (
                                <Spinner size="sm" />
                            ) : (
                                <Icon name="logout" size="sm" className="text-muted" />
                            )}
                            Keluar
                            {loggingOut && <span className="sr-only">, sedang diproses</span>}
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}

function menuItems(container: HTMLDivElement | null): HTMLElement[] {
    if (!container) {
        return [];
    }
    return Array.from(container.querySelectorAll<HTMLElement>('[role="menuitem"], [role="menuitemradio"]')).filter(
        (item) => !item.hasAttribute('disabled'),
    );
}
