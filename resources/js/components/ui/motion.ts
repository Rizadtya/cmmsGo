import { useEffect, useState } from 'react';

export function prefersReducedMotion(): boolean {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/**
 * Keeps something mounted for `exitMs` after `open` turns false, so it can animate out. Returns whether to
 * render it; while `open` is false and this is true, style it as leaving.
 */
export function usePresence(open: boolean, exitMs: number): boolean {
    const [present, setPresent] = useState(open);
    if (open && !present) {
        setPresent(true);
    }

    useEffect(() => {
        if (open || !present) {
            return;
        }
        const timer = window.setTimeout(() => setPresent(false), prefersReducedMotion() ? 0 : exitMs);
        return () => window.clearTimeout(timer);
    }, [open, present, exitMs]);

    return open || present;
}
