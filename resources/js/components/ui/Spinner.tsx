import { cx } from './classes';

interface Props {
    size?: 'sm' | 'md';
    /** When set, the spinner announces itself as a status (e.g. "Memuat…"); otherwise it is decorative. */
    label?: string;
    className?: string;
}

export default function Spinner({ size = 'md', label, className }: Props) {
    const svg = (
        <svg
            aria-hidden="true"
            focusable="false"
            viewBox="0 0 24 24"
            fill="none"
            className={cx('shrink-0 animate-spin', size === 'sm' ? 'size-4' : 'size-5', className)}
        >
            <circle cx="12" cy="12" r="9" stroke="currentColor" strokeOpacity="0.25" strokeWidth="3" />
            <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" strokeWidth="3" strokeLinecap="round" />
        </svg>
    );

    if (!label) {
        return svg;
    }

    return (
        <span role="status" className="inline-flex items-center">
            {svg}
            <span className="sr-only">{label}</span>
        </span>
    );
}
