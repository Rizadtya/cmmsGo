import type { ReactNode } from 'react';
import { cx, focusRing } from '@/components/ui/classes';

interface Props {
    /** Screen reader name of the table; also makes the scroll area a keyboard-focusable, labelled region. */
    caption?: string;
    /** Keeps the table header visible inside its scroll area. */
    stickyHeader?: boolean;
    /** Opts into a bounded vertical scroll area; other tables keep their natural page height. */
    maxHeight?: boolean;
    /** Lets the shared desktop density preference adjust this table's row padding. */
    densityAware?: boolean;
    children: ReactNode;
}

/** Keeps borders outside the inner horizontal/vertical scroll container. */
export default function TableWrapper({
    caption,
    stickyHeader = false,
    maxHeight = false,
    densityAware = true,
    children,
}: Props) {
    return (
        <div className="w-full max-w-full rounded-xl border border-border bg-surface shadow-xs">
            <div
                role={caption ? 'region' : undefined}
                aria-label={caption}
                tabIndex={caption ? 0 : undefined}
                className={cx(
                    'w-full max-w-full overflow-x-auto rounded-[inherit]',
                    maxHeight && 'max-h-[70dvh] overflow-y-auto',
                    caption && focusRing,
                )}
            >
                <table
                    className={cx(
                        'min-w-full divide-y divide-border text-left text-sm',
                        stickyHeader && '[&_thead]:sticky [&_thead]:top-0 [&_thead]:z-10 [&_thead]:shadow-sm',
                        densityAware && 'table-density-aware',
                    )}
                >
                    {caption && <caption className="sr-only">{caption}</caption>}
                    {children}
                </table>
            </div>
        </div>
    );
}
