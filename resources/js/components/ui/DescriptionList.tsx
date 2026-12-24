import type { ReactNode } from 'react';
import { cx } from './classes';

/** Label/value pairs: one column on mobile, two from `sm` up. */
export function DescriptionList({ className, children }: { className?: string; children: ReactNode }) {
    return <dl className={cx('grid grid-cols-1 gap-x-6 gap-y-4 sm:grid-cols-2', className)}>{children}</dl>;
}

interface ItemProps {
    label: ReactNode;
    /** Empty values (null, undefined, '') render as "—". */
    children?: ReactNode;
    /** Spans both columns, for long text such as notes. */
    full?: boolean;
    className?: string;
}

export function DescriptionItem({ label, children, full = false, className }: ItemProps) {
    const empty = children === null || children === undefined || children === '';

    return (
        <div className={cx('min-w-0', full && 'sm:col-span-2', className)}>
            <dt className="text-sm text-gray-600">{label}</dt>
            <dd className="mt-1 text-sm break-words text-gray-900">{empty ? '—' : children}</dd>
        </div>
    );
}

export default DescriptionList;
