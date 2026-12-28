import { Link } from '@inertiajs/react';
import { cx, focusRing } from './classes';
import Icon from './Icon';

export interface BreadcrumbItem {
    label: string;
    /** Omit for the current page. Internal destinations must be real application routes. */
    href?: string;
}

export default function Breadcrumbs({ items }: { items: BreadcrumbItem[] }) {
    if (items.length === 0) {
        return null;
    }

    return (
        <nav aria-label="Breadcrumb" className="min-w-0">
            <ol className="flex min-w-0 flex-wrap items-center gap-y-1 text-sm text-muted">
                {items.map((item, index) => {
                    const current = index === items.length - 1;
                    return (
                        <li key={item.href ?? `current-${item.label}`} className="flex min-w-0 items-center">
                            {index > 0 && <Icon name="chevron-right" size="sm" className="mx-1.5 shrink-0" />}
                            {item.href ? (
                                <Link
                                    href={item.href}
                                    className={cx('rounded-sm font-medium hover:text-ink hover:underline', focusRing)}
                                >
                                    {item.label}
                                </Link>
                            ) : (
                                <span aria-current={current ? 'page' : undefined} className="truncate text-ink">
                                    {item.label}
                                </span>
                            )}
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}
