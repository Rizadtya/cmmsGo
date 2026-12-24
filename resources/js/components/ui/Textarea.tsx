import { forwardRef, type TextareaHTMLAttributes } from 'react';
import { controlClass, cx } from './classes';

export type TextareaProps = TextareaHTMLAttributes<HTMLTextAreaElement>;

const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(function Textarea(
    { rows = 4, className, ...rest },
    ref,
) {
    return <textarea ref={ref} rows={rows} className={cx(controlClass, className)} {...rest} />;
});

export default Textarea;
