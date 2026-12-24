import { type ButtonHTMLAttributes, forwardRef, type ReactNode } from 'react';
import { type ButtonSize, type ButtonVariant, buttonClass } from './classes';
import Spinner from './Spinner';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    /** Shows a spinner, sets `aria-busy`, and disables the button. Keep the label (e.g. "Menyimpan…") as children. */
    loading?: boolean;
    /** Usually an `<Icon />`; replaced by the spinner while loading. */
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
            {loading ? <Spinner size="sm" /> : leadingIcon}
            {children}
        </button>
    );
});

export default Button;
