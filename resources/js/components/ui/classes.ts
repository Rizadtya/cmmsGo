export function cx(...parts: (string | false | null | undefined)[]): string {
    return parts.filter(Boolean).join(' ');
}

export const focusRing =
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus focus-visible:ring-offset-2 focus-visible:ring-offset-surface';

/** Shared look of text inputs, selects, and textareas (also exported as `inputClass` from FormField). */
export const controlClass =
    'block min-h-10 w-full rounded-lg border border-border bg-surface px-3 py-2 text-sm text-ink shadow-xs placeholder:text-muted focus:border-brand-700 focus:ring-2 focus:ring-focus focus:ring-offset-2 focus:ring-offset-surface focus:outline-none aria-invalid:border-status-danger aria-invalid:focus:ring-status-danger/40 disabled:cursor-not-allowed disabled:bg-subtle disabled:text-muted';

/*
 * Motion: 150–200 ms, no overshoot. `not-disabled:` (not `enabled:`) keeps links styled as buttons
 * consistent while a disabled button stays still.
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
    'inline-flex items-center justify-center gap-2 rounded-lg font-medium whitespace-nowrap',
    'disabled:cursor-not-allowed disabled:opacity-60 disabled:aria-busy:cursor-wait disabled:aria-busy:opacity-80',
    pressable,
);

const buttonVariants: Record<ButtonVariant, string> = {
    primary: 'bg-brand-700 text-white shadow-xs not-disabled:hover:bg-brand-800 not-disabled:active:bg-brand-900',
    secondary:
        'border border-border bg-surface text-ink shadow-xs not-disabled:hover:bg-subtle not-disabled:active:bg-border',
    danger: 'bg-red-600 text-white shadow-xs not-disabled:hover:bg-red-700 not-disabled:active:bg-red-800 dark:bg-red-700 dark:not-disabled:hover:bg-red-600',
    // A destructive choice that must not compete with the primary action; its dialog uses `danger`.
    dangerOutline:
        'border border-border bg-surface text-status-danger shadow-xs not-disabled:hover:bg-red-50 not-disabled:active:bg-red-100 dark:not-disabled:hover:bg-red-950/60 dark:not-disabled:active:bg-red-950',
    ghost: 'text-ink not-disabled:hover:bg-subtle not-disabled:active:bg-border',
};

// md keeps a 44px touch target on small screens and 40px from `sm` up.
const buttonSizes: Record<ButtonSize, string> = {
    sm: 'min-h-9 px-3 py-1.5 text-sm',
    md: 'min-h-11 px-4 py-2 text-sm sm:min-h-10',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md', className?: string): string {
    return cx(buttonBase, focusRing, buttonVariants[variant], buttonSizes[size], className);
}

/** Icon-only button on a surface; the caller sets the size (at least 44px on touch screens). */
export const iconButtonClass = cx(
    'inline-flex shrink-0 items-center justify-center rounded-lg text-muted hover:bg-subtle hover:text-ink active:bg-border',
    pressable,
    focusRing,
);

export type RowActionTone = 'gray' | 'green' | 'yellow' | 'red';

const rowActionTones: Record<RowActionTone, string> = {
    gray: 'text-ink not-disabled:hover:bg-subtle not-disabled:active:bg-border',
    green: 'text-green-700 not-disabled:hover:bg-green-50 not-disabled:active:bg-green-100 dark:text-green-300 dark:not-disabled:hover:bg-green-950/60 dark:not-disabled:active:bg-green-950',
    yellow: 'text-yellow-800 not-disabled:hover:bg-yellow-50 not-disabled:active:bg-yellow-100 dark:text-yellow-200 dark:not-disabled:hover:bg-yellow-950/60 dark:not-disabled:active:bg-yellow-950',
    red: 'text-red-700 not-disabled:hover:bg-red-50 not-disabled:active:bg-red-100 dark:text-red-300 dark:not-disabled:hover:bg-red-950/60 dark:not-disabled:active:bg-red-950',
};

/** Text-only row actions in tables: 44px tall on touch screens, 36px in the desktop table. */
export function rowActionClass(tone: RowActionTone): string {
    return cx(
        'inline-flex min-h-11 items-center gap-1.5 rounded-lg px-2.5 text-sm font-medium disabled:cursor-not-allowed disabled:opacity-50 md:min-h-9',
        pressable,
        focusRing,
        rowActionTones[tone],
    );
}

export type Tone = 'gray' | 'green' | 'yellow' | 'orange' | 'red' | 'blue' | 'indigo';
