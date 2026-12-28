import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { cx, focusRing, type Tone } from './classes';

interface Props {
    label: ReactNode;
    value: ReactNode;
    /** Short context under the value, e.g. "3 terlambat". */
    description?: ReactNode;
    /** Coloured accent bar for states that need attention; omit for neutral figures. */
    tone?: Tone;
    /** Makes the whole card a link (e.g. to a pre-filtered list) with a visible focus ring. */
    href?: string;
    className?: string;
}

const accents: Record<Tone, string> = {
    gray: 'border-l-gray-400 dark:border-l-gray-500',
    green: 'border-l-green-600 dark:border-l-green-400',
    yellow: 'border-l-yellow-500 dark:border-l-yellow-400',
    orange: 'border-l-orange-500 dark:border-l-orange-400',
    red: 'border-l-red-600 dark:border-l-red-400',
    blue: 'border-l-blue-600 dark:border-l-blue-400',
    indigo: 'border-l-indigo-600 dark:border-l-indigo-400',
};

export default function StatCard({ label, value, description, tone, href, className }: Props) {
    const classes = cx(
        'flex flex-col gap-1 rounded-xl border border-border bg-surface p-4 shadow-xs',
        tone && cx('border-l-4', accents[tone]),
        href &&
            cx(
                'transition-colors duration-150 hover:bg-subtle hover:shadow-sm motion-reduce:transition-none',
                focusRing,
            ),
        className,
    );
    const content = (
        <>
            <span className="text-sm font-medium text-muted">{label}</span>
            <span className="text-2xl font-semibold text-ink tabular-nums">{value}</span>
            {description !== undefined && <span className="text-sm text-muted">{description}</span>}
        </>
    );

    if (href) {
        return (
            <Link href={href} className={classes}>
                {content}
            </Link>
        );
    }

    return <div className={classes}>{content}</div>;
}
