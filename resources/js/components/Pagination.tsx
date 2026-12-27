import { Link } from '@inertiajs/react';
import { cx, focusRing } from '@/components/ui/classes';
import type { Paginated, PaginationLink } from '@/types';

// The paginator sends English labels with HTML entities; map them instead of injecting HTML.
function linkLabel(link: PaginationLink): string {
    if (link.label.includes('Previous')) {
        return '‹ Sebelumnya';
    }
    if (link.label.includes('Next')) {
        return 'Berikutnya ›';
    }
    return link.label;
}

const base =
    'inline-flex min-h-10 min-w-10 items-center justify-center rounded-md border px-3 text-sm font-medium tabular-nums';

interface Props {
    paginator: Paginated<unknown>;
    /** Keeps the scroll position, for a list further down a page. */
    preserveScroll?: boolean;
}

export default function Pagination({ paginator, preserveScroll = false }: Props) {
    if (paginator.last_page <= 1) {
        return null;
    }

    return (
        <nav aria-label="Navigasi halaman" className="flex flex-col items-center justify-between gap-3 sm:flex-row">
            {paginator.from !== null && paginator.to !== null && (
                <p className="text-sm text-gray-600">
                    Menampilkan {paginator.from}–{paginator.to} dari {paginator.total}
                </p>
            )}
            <ul className="flex flex-wrap items-center justify-center gap-1">
                {paginator.links.map((link, index) => {
                    const text = linkLabel(link);
                    if (link.url === null || link.page === undefined) {
                        return (
                            <li key={index}>
                                <span
                                    aria-disabled="true"
                                    className={cx(base, 'cursor-not-allowed border-gray-200 bg-gray-50 text-gray-500')}
                                >
                                    {text}
                                </span>
                            </li>
                        );
                    }
                    return (
                        <li key={index}>
                            <Link
                                href={link.url}
                                preserveScroll={preserveScroll}
                                aria-current={link.active ? 'page' : undefined}
                                className={cx(
                                    base,
                                    focusRing,
                                    link.active
                                        ? 'border-brand-700 bg-brand-700 text-white'
                                        : 'border-gray-300 bg-white text-gray-700 hover:bg-gray-50 hover:text-gray-900',
                                )}
                            >
                                {text}
                            </Link>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
