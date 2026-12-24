import type { ReactNode } from 'react';
import { cx } from './classes';

export type CardPadding = 'none' | 'sm' | 'md';

interface Props {
    title?: ReactNode;
    description?: ReactNode;
    /** Buttons or links shown at the right of the header (stacked under it on mobile). */
    actions?: ReactNode;
    /** Heading level for `title`; use `h3` when the card sits under another section heading. */
    titleAs?: 'h2' | 'h3';
    /** `none` lets tables or lists run edge to edge. Default `md`. */
    padding?: CardPadding;
    className?: string;
    children?: ReactNode;
}

const paddings: Record<CardPadding, string> = {
    none: '',
    sm: 'p-4',
    md: 'p-4 md:p-6',
};

export default function Card({
    title,
    description,
    actions,
    titleAs: Heading = 'h2',
    padding = 'md',
    className,
    children,
}: Props) {
    const hasHeader = title !== undefined || description !== undefined || actions !== undefined;

    return (
        <section className={cx('rounded-lg border border-gray-200 bg-white', className)}>
            {hasHeader && (
                <header
                    className={cx(
                        'flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between',
                        padding === 'none' ? 'border-b border-gray-200 p-4' : paddings[padding],
                        padding !== 'none' && children !== undefined && 'pb-0 md:pb-0',
                    )}
                >
                    <div className="min-w-0">
                        {title !== undefined && (
                            <Heading className="text-base font-semibold text-gray-900">{title}</Heading>
                        )}
                        {description !== undefined && <p className="mt-1 text-sm text-gray-600">{description}</p>}
                    </div>
                    {actions !== undefined && <div className="flex shrink-0 flex-wrap gap-2">{actions}</div>}
                </header>
            )}
            {children !== undefined && (
                <div className={cx(paddings[padding], hasHeader && padding !== 'none' && 'pt-4 md:pt-4')}>
                    {children}
                </div>
            )}
        </section>
    );
}
