import type { ReactNode } from 'react';
import { cx } from './classes';
import Icon, { type IconName } from './Icon';

export type AlertTone = 'info' | 'success' | 'warning' | 'error';

interface Props {
    tone?: AlertTone;
    title?: ReactNode;
    children?: ReactNode;
    className?: string;
}

const tones: Record<AlertTone, { box: string; icon: IconName; iconColor: string }> = {
    info: {
        box: 'border-blue-200 bg-blue-50 text-blue-800 dark:border-blue-800 dark:bg-blue-950/60 dark:text-blue-200',
        icon: 'info',
        iconColor: 'text-blue-600 dark:text-blue-400',
    },
    success: {
        box: 'border-green-200 bg-green-50 text-green-800 dark:border-green-800 dark:bg-green-950/60 dark:text-green-200',
        icon: 'check',
        iconColor: 'text-green-600 dark:text-green-400',
    },
    warning: {
        box: 'border-yellow-200 bg-yellow-50 text-yellow-800 dark:border-yellow-800 dark:bg-yellow-950/60 dark:text-yellow-200',
        icon: 'alert',
        iconColor: 'text-yellow-600 dark:text-yellow-400',
    },
    error: {
        box: 'border-red-200 bg-red-50 text-red-800 dark:border-red-800 dark:bg-red-950/60 dark:text-red-200',
        icon: 'alert',
        iconColor: 'text-red-600 dark:text-red-400',
    },
};

/** Inline message box. `error` uses `role="alert"` so it is announced as soon as it appears. */
export default function Alert({ tone = 'info', title, children, className }: Props) {
    const style = tones[tone];

    return (
        <div
            role={tone === 'error' ? 'alert' : 'status'}
            className={cx('flex items-start gap-3 rounded-lg border px-4 py-3 text-sm', style.box, className)}
        >
            <Icon name={style.icon} className={cx('mt-px', style.iconColor)} />
            <div className="min-w-0 flex-1">
                {title !== undefined && <p className="font-semibold">{title}</p>}
                {children !== undefined && <div className={cx(title !== undefined && 'mt-1')}>{children}</div>}
            </div>
        </div>
    );
}
