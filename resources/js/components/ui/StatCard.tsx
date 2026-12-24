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
    gray: 'border-l-gray-400',
    green: 'border-l-green-600',
    yellow: 'border-l-yellow-500',
    orange: 'border-l-orange-500',
    red: 'border-l-red-600',
    blue: 'border-l-blue-600',
};

export default function StatCard({ label, value, description, tone, href, className }: Props) {
    const classes = cx(
        'flex flex-col gap-1 rounded-lg border border-gray-200 bg-white p-4',
        tone && cx('border-l-4', accents[tone]),
        href && cx('transition-colors hover:bg-gray-50 hover:shadow-sm', focusRing),
        className,
    );
    const content = (
        <>
            <span className="text-sm font-medium text-gray-600">{label}</span>
            <span className="text-2xl font-semibold text-gray-900 tabular-nums">{value}</span>
            {description !== undefined && <span className="text-sm text-gray-600">{description}</span>}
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
