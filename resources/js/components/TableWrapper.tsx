import type { ReactNode } from 'react';
import { cx, focusRing } from '@/components/ui/classes';

interface Props {
    /** Screen reader name of the table; also makes the scroll area a keyboard-focusable, labelled region. */
    caption?: string;
    children: ReactNode;
}

/** Scrolls wide tables horizontally so the page itself never grows wider than the viewport. */
export default function TableWrapper({ caption, children }: Props) {
    return (
        <div
            role={caption ? 'region' : undefined}
            aria-label={caption}
            tabIndex={caption ? 0 : undefined}
            className={cx(
                'w-full max-w-full overflow-x-auto rounded-xl border border-border bg-surface shadow-xs',
                caption && focusRing,
            )}
        >
            <table className="min-w-full divide-y divide-border text-left text-sm">
                {caption && <caption className="sr-only">{caption}</caption>}
                {children}
            </table>
        </div>
    );
}
