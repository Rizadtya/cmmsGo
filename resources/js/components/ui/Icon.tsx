import type { ReactNode } from 'react';
import { cx } from './classes';

const paths = {
    dashboard: (
        <>
            <rect x="4" y="4" width="7" height="7" rx="1.5" />
            <rect x="13" y="4" width="7" height="4" rx="1.5" />
            <rect x="13" y="10" width="7" height="10" rx="1.5" />
            <rect x="4" y="13" width="7" height="7" rx="1.5" />
        </>
    ),
    wrench: <path d="M14.5 4.5a4.5 4.5 0 0 0-4.2 6.1L4 17v3h3l6.4-6.3a4.5 4.5 0 0 0 6.1-4.2l-2.8 2-2.6-.6-.6-2.6z" />,
    calendar: (
        <>
            <rect x="3.5" y="5" width="17" height="15.5" rx="2" />
            <path d="M3.5 10h17M8 3v4M16 3v4" />
        </>
    ),
    cube: <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9" />,
    'map-pin': (
        <>
            <path d="M12 21s-7-6-7-11.5a7 7 0 0 1 14 0C19 15 12 21 12 21z" />
            <circle cx="12" cy="9.5" r="2.5" />
        </>
    ),
    chart: <path d="M4 20h16M7 16v-5M12 16V6M17 16v-8" />,
    users: (
        <>
            <circle cx="9" cy="8" r="3.5" />
            <path d="M2.5 20a6.5 6.5 0 0 1 13 0M15.5 4.7a3.5 3.5 0 0 1 0 6.6M18 14.2a6.5 6.5 0 0 1 3.5 5.8" />
        </>
    ),
    plus: <path d="M12 5v14M5 12h14" />,
    search: (
        <>
            <circle cx="11" cy="11" r="6.5" />
            <path d="M20 20l-4.4-4.4" />
        </>
    ),
    x: <path d="M6 6l12 12M18 6L6 18" />,
    check: <path d="M5 12.5l4.5 4.5L19 7" />,
    'chevron-down': <path d="M6 9l6 6 6-6" />,
    'chevron-right': <path d="M9 6l6 6-6 6" />,
    'chevron-left': <path d="M15 6l-6 6 6 6" />,
    menu: <path d="M4 6h16M4 12h16M4 18h16" />,
    logout: <path d="M9 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h3M16 8l4 4-4 4M20 12H9" />,
    download: <path d="M12 4v11M7 10l5 5 5-5M5 20h14" />,
    camera: (
        <>
            <path d="M4 8h3l2-3h6l2 3h3a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V9a1 1 0 0 1 1-1z" />
            <circle cx="12" cy="13.5" r="3.5" />
        </>
    ),
    alert: <path d="M10.3 4.3a2 2 0 0 1 3.4 0l7.3 12.6a2 2 0 0 1-1.7 3H4.7a2 2 0 0 1-1.7-3zM12 9.5v4M12 17h.01" />,
    info: (
        <>
            <circle cx="12" cy="12" r="9" />
            <path d="M12 11v5M12 8h.01" />
        </>
    ),
    clock: (
        <>
            <circle cx="12" cy="12" r="9" />
            <path d="M12 7v5l3 2" />
        </>
    ),
    'arrow-left': <path d="M19 12H5M11 6l-6 6 6 6" />,
    pencil: <path d="M4 20l1-4.5L15.5 5a2.1 2.1 0 0 1 3 3L8 18.5zM13.5 7l3 3" />,
    trash: <path d="M4 7h16M10 4h4M6 7l1 13h10l1-13M10 11v6M14 11v6" />,
    power: <path d="M12 3v9M7.5 6.5a7 7 0 1 0 9 0" />,
    inbox: <path d="M4 13l2.5-8h11l2.5 8v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1zM4 13h4.5l1.5 3h4l1.5-3H20" />,
    lock: (
        <>
            <rect x="5" y="11" width="14" height="9.5" rx="2" />
            <path d="M8 11V7.5a4 4 0 0 1 8 0V11" />
        </>
    ),
} satisfies Record<string, ReactNode>;

export type IconName = keyof typeof paths;

export type IconSize = 'sm' | 'md' | 'lg';

const sizes: Record<IconSize, string> = {
    sm: 'size-4',
    md: 'size-5',
    lg: 'size-6',
};

interface Props {
    name: IconName;
    /** 16, 20 (default), or 24px. Use this instead of a `size-*` class so sizes never conflict. */
    size?: IconSize;
    className?: string;
}

/** Decorative outline icon; always hidden from assistive tech, so pair it with visible or sr-only text. */
export default function Icon({ name, size = 'md', className }: Props) {
    return (
        <svg
            aria-hidden="true"
            focusable="false"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.75}
            strokeLinecap="round"
            strokeLinejoin="round"
            className={cx('shrink-0', sizes[size], className)}
        >
            {paths[name]}
        </svg>
    );
}
