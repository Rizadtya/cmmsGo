import { forwardRef, type SelectHTMLAttributes } from 'react';
import { controlClass, cx } from './classes';

export type SelectProps = SelectHTMLAttributes<HTMLSelectElement>;

/** Native `<select>`; pass `<option>` elements as children. */
const Select = forwardRef<HTMLSelectElement, SelectProps>(function Select({ className, children, ...rest }, ref) {
    return (
        <select ref={ref} className={cx(controlClass, className)} {...rest}>
            {children}
        </select>
    );
});

export default Select;
