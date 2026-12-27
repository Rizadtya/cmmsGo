/** Joins class names, skipping falsy parts so conditional classes read inline. */
export function cx(...parts: Array<string | false | null | undefined>): string {
    return parts.filter(Boolean).join(' ');
}

/** The one keyboard focus ring for buttons, links, and other clickable elements. */
export const focusRing =
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-600 focus-visible:ring-offset-2';

/** Shared look of text inputs, selects, and textareas (also exported as `inputClass` from FormField). */
export const controlClass =
    'block min-h-10 w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm text-gray-900 shadow-xs placeholder:text-gray-500 focus:border-brand-700 focus:ring-2 focus:ring-brand-600 focus:ring-offset-2 focus:outline-none aria-invalid:border-red-600 aria-invalid:focus:ring-red-600/40 disabled:cursor-not-allowed disabled:bg-gray-100 disabled:text-gray-500';

/*
 * Motion: 150–250 ms, no overshoot. `not-disabled:` (not `enabled:`) so that links styled as buttons
 * match too, while a disabled button stays still.
 */

/** Press feedback for anything that acts like a button; each variant adds its own pressed colour. */
export const pressable =
    'transition duration-150 ease-out motion-safe:not-disabled:active:scale-[0.98] motion-reduce:transition-none';

/** Fade-in for content as it first appears. Only for elements that stay mounted through data refreshes. */
export const fadeIn = 'motion-safe:animate-fade-in';

/** Fade for dialogs and backdrops: `starting:` covers opening, the caller adds `opacity-0` to close. */
export const overlayMotion = 'transition duration-150 ease-out starting:opacity-0 motion-reduce:transition-none';

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'dangerOutline' | 'ghost';
export type ButtonSize = 'sm' | 'md';

const buttonBase = cx(
    'inline-flex items-center justify-center gap-2 rounded-md font-medium whitespace-nowrap',
    'disabled:cursor-not-allowed disabled:opacity-60 disabled:aria-busy:cursor-wait disabled:aria-busy:opacity-80',
    pressable,
);

const buttonVariants: Record<ButtonVariant, string> = {
    primary: 'bg-brand-700 text-white shadow-xs not-disabled:hover:bg-brand-800 not-disabled:active:bg-brand-900',
    secondary:
        'border border-gray-300 bg-white text-gray-700 shadow-xs not-disabled:hover:bg-gray-50 not-disabled:hover:text-gray-900 not-disabled:active:bg-gray-100',
    danger: 'bg-red-600 text-white shadow-xs not-disabled:hover:bg-red-700 not-disabled:active:bg-red-800',
    // A destructive choice that must not compete with the primary action; its dialog uses `danger`.
    dangerOutline:
        'border border-gray-300 bg-white text-red-700 shadow-xs not-disabled:hover:bg-red-50 not-disabled:hover:text-red-800 not-disabled:active:bg-red-100',
    ghost: 'text-gray-700 not-disabled:hover:bg-gray-100 not-disabled:hover:text-gray-900 not-disabled:active:bg-gray-200',
};

// md keeps a 44px touch target on small screens and 40px from `sm` up.
const buttonSizes: Record<ButtonSize, string> = {
    sm: 'min-h-9 px-3 py-1.5 text-sm',
    md: 'min-h-11 px-4 py-2 text-sm sm:min-h-10',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md', className?: string): string {
    return cx(buttonBase, focusRing, buttonVariants[variant], buttonSizes[size], className);
}

/** Icon-only button on a light background; the caller sets the size (at least 44px on touch screens). */
export const iconButtonClass = cx(
    'inline-flex shrink-0 items-center justify-center rounded-md text-gray-600 hover:bg-gray-100 hover:text-gray-900 active:bg-gray-200',
    pressable,
    focusRing,
);

export type RowActionTone = 'gray' | 'green' | 'yellow' | 'red';

const rowActionTones: Record<RowActionTone, string> = {
    gray: 'text-gray-700 not-disabled:hover:bg-gray-100 not-disabled:hover:text-gray-900 not-disabled:active:bg-gray-200',
    green: 'text-green-700 not-disabled:hover:bg-green-50 not-disabled:hover:text-green-800 not-disabled:active:bg-green-100',
    yellow: 'text-yellow-800 not-disabled:hover:bg-yellow-50 not-disabled:hover:text-yellow-900 not-disabled:active:bg-yellow-100',
    red: 'text-red-700 not-disabled:hover:bg-red-50 not-disabled:hover:text-red-800 not-disabled:active:bg-red-100',
};

/** Text-only row actions in tables: 44px tall on touch screens, 36px in the desktop table. */
export function rowActionClass(tone: RowActionTone): string {
    return cx(
        'inline-flex min-h-11 items-center gap-1.5 rounded-md px-2.5 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 md:min-h-9',
        pressable,
        focusRing,
        rowActionTones[tone],
    );
}

export type Tone = 'gray' | 'green' | 'yellow' | 'orange' | 'red' | 'blue';
