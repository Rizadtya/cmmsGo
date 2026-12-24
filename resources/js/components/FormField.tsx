import type { ReactNode } from 'react';
import { controlClass } from '@/components/ui/classes';

/** Kept for existing forms; new code should use `Input`, `Select`, or `Textarea` from `@/components/ui`. */
export const inputClass = controlClass;

/** Id for the error message, to pass as the input's `aria-describedby`. */
export function errorId(id: string): string {
    return `${id}-error`;
}

/** Id for the hint text, to pass as the input's `aria-describedby` while there is no error. */
export function hintId(id: string): string {
    return `${id}-hint`;
}

interface Props {
    id: string;
    label: string;
    error?: string;
    hint?: string;
    required?: boolean;
    children: ReactNode;
}

export default function FormField({ id, label, error, hint, required = false, children }: Props) {
    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={id} className="text-sm font-medium text-gray-700">
                {label}
                {required && (
                    <span aria-hidden="true" className="ml-0.5 text-red-600">
                        *
                    </span>
                )}
            </label>
            {children}
            {hint && !error && (
                <p id={hintId(id)} className="text-sm text-gray-600">
                    {hint}
                </p>
            )}
            {error && (
                <p id={errorId(id)} className="text-sm text-red-600">
                    {error}
                </p>
            )}
        </div>
    );
}
