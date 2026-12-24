import { forwardRef, type InputHTMLAttributes } from 'react';
import { controlClass, cx } from './classes';

export type InputProps = InputHTMLAttributes<HTMLInputElement>;

/** Text-like input (text, email, date, search, number…). Use `Checkbox` for checkboxes. */
const Input = forwardRef<HTMLInputElement, InputProps>(function Input({ type = 'text', className, ...rest }, ref) {
    return <input ref={ref} type={type} className={cx(controlClass, className)} {...rest} />;
});

export default Input;
