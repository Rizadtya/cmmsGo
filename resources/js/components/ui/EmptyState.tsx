import type { ReactNode } from 'react';
import { cx } from './classes';
import Icon, { type IconName } from './Icon';

interface Props {
    title: ReactNode;
    description?: ReactNode;
    /** Defaults to `inbox`. */
    icon?: IconName;
    /** A real next step such as a `LinkButton`; leave it out when the user cannot act. */
    action?: ReactNode;
    className?: string;
}

export default function EmptyState({ title, description, icon = 'inbox', action, className }: Props) {
    return (
        <div className={cx('flex flex-col items-center gap-3 px-4 py-10 text-center', className)}>
            <span className="flex size-12 items-center justify-center rounded-full bg-gray-100 text-gray-500">
                <Icon name={icon} size="lg" />
            </span>
            <div className="max-w-sm">
                <p className="text-sm font-semibold text-gray-900">{title}</p>
                {description !== undefined && <p className="mt-1 text-sm text-gray-600">{description}</p>}
            </div>
            {action !== undefined && <div className="mt-1 flex flex-wrap justify-center gap-2">{action}</div>}
        </div>
    );
}
