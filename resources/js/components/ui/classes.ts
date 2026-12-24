/** Joins class names, skipping falsy parts so conditional classes read inline. */
export function cx(...parts: Array<string | false | null | undefined>): string {
    return parts.filter(Boolean).join(' ');
}

/** The one keyboard focus ring for buttons, links, and other clickable elements. */
export const focusRing =
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-gray-900/40 focus-visible:ring-offset-2';

/** Shared look of text inputs, selects, and textareas (also exported as `inputClass` from FormField). */
export const controlClass =
    'block min-h-10 w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-900 shadow-xs placeholder:text-gray-500 focus:border-gray-900 focus:ring-2 focus:ring-gray-900/40 focus:ring-offset-2 focus:outline-none aria-invalid:border-red-600 aria-invalid:focus:ring-red-600/40 disabled:cursor-not-allowed disabled:bg-gray-100 disabled:text-gray-500';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost';
export type ButtonSize = 'sm' | 'md';

const buttonBase =
    'inline-flex items-center justify-center gap-2 rounded-md font-medium whitespace-nowrap transition-colors disabled:cursor-not-allowed disabled:opacity-60';

const buttonVariants: Record<ButtonVariant, string> = {
    primary: 'bg-gray-900 text-white shadow-xs hover:bg-gray-800',
    secondary: 'border border-gray-300 bg-white text-gray-700 shadow-xs hover:bg-gray-50 hover:text-gray-900',
    danger: 'bg-red-600 text-white shadow-xs hover:bg-red-700',
    ghost: 'text-gray-700 hover:bg-gray-100 hover:text-gray-900',
};

// md keeps a 44px touch target on small screens and 40px from `sm` up.
const buttonSizes: Record<ButtonSize, string> = {
    sm: 'min-h-9 px-3 py-1.5 text-sm',
    md: 'min-h-11 px-4 py-2 text-sm sm:min-h-10',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md', className?: string): string {
    return cx(buttonBase, focusRing, buttonVariants[variant], buttonSizes[size], className);
}

export type Tone = 'gray' | 'green' | 'yellow' | 'orange' | 'red' | 'blue';
