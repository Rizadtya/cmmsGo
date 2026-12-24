import { forwardRef, type InputHTMLAttributes, type ReactNode, useId } from 'react';
import { cx } from './classes';

export interface CheckboxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
    /** Visible label; the whole row (min 40px tall) becomes the click target. Omit it to label the box yourself. */
    label?: ReactNode;
    /** Extra help text under the label, linked through `aria-describedby`. */
    description?: ReactNode;
}

const boxClass =
    'size-4 shrink-0 cursor-pointer rounded border-gray-300 accent-gray-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-gray-900/40 focus-visible:ring-offset-2 aria-invalid:outline-2 aria-invalid:outline-red-600 disabled:cursor-not-allowed';

const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(function Checkbox(
    { label, description, id, className, disabled, 'aria-describedby': describedBy, ...rest },
    ref,
) {
    const generatedId = useId();
    const inputId = id ?? generatedId;
    const descriptionId = description ? `${inputId}-description` : undefined;
    const box = (
        <input
            ref={ref}
            id={inputId}
            type="checkbox"
            disabled={disabled}
            aria-describedby={[describedBy, descriptionId].filter(Boolean).join(' ') || undefined}
            className={cx(boxClass, label === undefined && className)}
            {...rest}
        />
    );

    if (label === undefined) {
        return box;
    }

    return (
        <div className={cx('flex flex-col', className)}>
            <label
                htmlFor={inputId}
                className={cx(
                    'flex min-h-10 items-center gap-2 text-sm',
                    disabled ? 'cursor-not-allowed text-gray-500' : 'cursor-pointer text-gray-900',
                )}
            >
                {box}
                <span>{label}</span>
            </label>
            {description && (
                <p id={descriptionId} className="-mt-1 pl-6 text-sm text-gray-600">
                    {description}
                </p>
            )}
        </div>
    );
});

export default Checkbox;
