import type { ReactNode } from 'react';
import { cx } from './classes';

const defaultLabel = 'Memuat…';

/** A single neutral placeholder block; size it with `className`. Hidden from assistive tech. */
export function Skeleton({ className }: { className?: string }) {
    return <div aria-hidden="true" className={cx('animate-pulse rounded-lg bg-border', className)} />;
}

function Status({ label, className, children }: { label: string; className?: string; children: ReactNode }) {
    return (
        <div role="status" className={className}>
            <span className="sr-only">{label}</span>
            {children}
        </div>
    );
}

interface GroupProps {
    /** Screen reader text, e.g. "Memuat statistik…". */
    label?: string;
    className?: string;
}

export function SkeletonText({ lines = 3, label = defaultLabel, className }: GroupProps & { lines?: number }) {
    return (
        <Status label={label} className={cx('flex flex-col gap-2', className)}>
            {Array.from({ length: lines }, (_, index) => (
                <Skeleton key={index} className={cx('h-4', index === lines - 1 && lines > 1 ? 'w-2/3' : 'w-full')} />
            ))}
        </Status>
    );
}

/** Placeholder shaped like activity timeline entries (round icon plus two lines). */
export function SkeletonTimeline({ rows = 3, label = defaultLabel, className }: GroupProps & { rows?: number }) {
    return (
        <Status label={label} className={cx('flex flex-col gap-5', className)}>
            {Array.from({ length: rows }, (_, index) => (
                <div key={index} className="flex gap-3">
                    <Skeleton className="size-8 shrink-0 rounded-full" />
                    <div className="flex flex-1 flex-col gap-2 pt-1">
                        <Skeleton className="h-4 w-1/3" />
                        <Skeleton className="h-3 w-1/4" />
                    </div>
                </div>
            ))}
        </Status>
    );
}

/** Placeholder for a grid of `StatCard`s. */
export function SkeletonCards({ count = 4, label = defaultLabel, className }: GroupProps & { count?: number }) {
    return (
        <Status label={label} className={cx('grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4', className)}>
            {Array.from({ length: count }, (_, index) => (
                <div
                    key={index}
                    className="flex flex-col gap-3 rounded-xl border border-border bg-surface p-4 shadow-xs"
                >
                    <Skeleton className="h-4 w-24" />
                    <Skeleton className="h-8 w-16" />
                    <Skeleton className="h-3 w-32" />
                </div>
            ))}
        </Status>
    );
}

/** Placeholder for a `TableWrapper` table. */
export function SkeletonTable({
    rows = 5,
    columns = 4,
    label = defaultLabel,
    className,
}: GroupProps & { rows?: number; columns?: number }) {
    return (
        <Status label={label} className={cx('overflow-hidden rounded-xl border border-border bg-surface', className)}>
            <div className="flex gap-4 border-b border-border bg-surface-raised px-4 py-3">
                {Array.from({ length: columns }, (_, index) => (
                    <Skeleton key={index} className="h-3 flex-1" />
                ))}
            </div>
            <div className="divide-y divide-border">
                {Array.from({ length: rows }, (_, row) => (
                    <div key={row} className="flex gap-4 px-4 py-3">
                        {Array.from({ length: columns }, (_, column) => (
                            <Skeleton key={column} className="h-4 flex-1" />
                        ))}
                    </div>
                ))}
            </div>
        </Status>
    );
}

export default Skeleton;
