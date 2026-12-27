import { type ButtonHTMLAttributes, forwardRef, type ReactNode } from 'react';
import { type ButtonSize, type ButtonVariant, buttonClass, cx } from './classes';
import Spinner from './Spinner';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    /**
     * Pass the request's `processing` state: it disables the button, sets `aria-busy`, and lays a spinner
     * over the label. Keep the label the same while loading so the button does not change width.
     */
    loading?: boolean;
    /** Usually an `<Icon />`. */
    leadingIcon?: ReactNode;
}

const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
    {
        variant = 'primary',
        size = 'md',
        loading = false,
        leadingIcon,
        type = 'button',
        disabled,
        className,
        children,
        ...rest
    },
    ref,
) {
    return (
        <button
            ref={ref}
            type={type}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            className={buttonClass(variant, size, className)}
            {...rest}
        >
            <span className="relative inline-flex items-center justify-center">
                {/* Hidden with opacity, not removed, so the width and the accessible name stay put. */}
                <span className={cx('inline-flex items-center gap-2', loading && 'opacity-0')}>
                    {leadingIcon}
                    {children}
                </span>
                {loading && (
                    <>
                        <Spinner size="sm" className="absolute inset-0 m-auto" />
                        <span className="sr-only">, sedang diproses</span>
                    </>
                )}
            </span>
        </button>
    );
});

export default Button;
