import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Breadcrumbs, { type BreadcrumbItem } from './Breadcrumbs';
import { cx, focusRing } from './classes';
import Icon from './Icon';

interface Props {
    /** Rendered as the page's only `h1`. */
    title: ReactNode;
    description?: ReactNode;
    /** Primary page actions, e.g. a `LinkButton` to the create page. */
    actions?: ReactNode;
    /** Optional semantic path above the title; the current page omits `href`. */
    breadcrumbs?: BreadcrumbItem[];
    /** Optional "← label" link above the title when breadcrumbs are not supplied. */
    back?: { href: string; label: string };
    className?: string;
}

export default function PageHeader({ title, description, actions, breadcrumbs, back, className }: Props) {
    return (
        <div className={cx('mb-6 flex flex-col gap-3', className)}>
            {breadcrumbs && breadcrumbs.length > 0 ? (
                <Breadcrumbs items={breadcrumbs} />
            ) : (
                back && (
                    <Link
                        href={back.href}
                        className={cx(
                            'inline-flex min-h-10 items-center gap-1 self-start rounded-lg text-sm font-medium text-muted hover:text-ink',
                            focusRing,
                        )}
                    >
                        <Icon name="arrow-left" size="sm" />
                        {back.label}
                    </Link>
                )
            )}
            <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div className="min-w-0">
                    <h1 className="text-2xl leading-tight font-semibold tracking-tight text-ink sm:text-[1.75rem]">
                        {title}
                    </h1>
                    {description !== undefined && <p className="mt-1.5 text-sm text-muted">{description}</p>}
                </div>
                {actions !== undefined && <div className="flex shrink-0 flex-wrap gap-2">{actions}</div>}
            </div>
        </div>
    );
}
