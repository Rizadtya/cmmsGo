export type ThemePreference = 'light' | 'dark' | 'system';

export const THEME_STORAGE_KEY = 'cmms-theme';

const themeEvent = 'cmms:theme-change';
const systemQuery = '(prefers-color-scheme: dark)';
const themeColors = {
    light: '#F4F7F6',
    dark: '#0B151A',
} as const;

let fallbackPreference: ThemePreference = 'system';
let initialized = false;

function isThemePreference(value: string | null): value is ThemePreference {
    return value === 'light' || value === 'dark' || value === 'system';
}

export function getThemePreference(): ThemePreference {
    if (typeof window === 'undefined') {
        return fallbackPreference;
    }

    try {
        const stored = window.localStorage.getItem(THEME_STORAGE_KEY);
        if (isThemePreference(stored)) {
            fallbackPreference = stored;
        }
    } catch {
        // The in-memory preference still works when storage is unavailable.
    }

    return fallbackPreference;
}

function prefersDark(): boolean {
    return typeof window !== 'undefined' && window.matchMedia(systemQuery).matches;
}

export function applyTheme(preference: ThemePreference = getThemePreference()): void {
    if (typeof document === 'undefined') {
        return;
    }

    const dark = preference === 'dark' || (preference === 'system' && prefersDark());
    const root = document.documentElement;
    root.classList.toggle('dark', dark);
    root.classList.toggle('light', !dark);
    root.dataset.theme = preference;
    root.style.colorScheme = dark ? 'dark' : 'light';

    document
        .querySelector<HTMLMetaElement>('meta[name="theme-color"]')
        ?.setAttribute('content', themeColors[dark ? 'dark' : 'light']);
}

function announceThemeChange(): void {
    window.dispatchEvent(new Event(themeEvent));
}

export function setThemePreference(preference: ThemePreference): void {
    fallbackPreference = preference;
    try {
        window.localStorage.setItem(THEME_STORAGE_KEY, preference);
    } catch {
        // Applying the selected theme is still useful when persistence is blocked.
    }
    applyTheme(preference);
    announceThemeChange();
}

export function subscribeToTheme(callback: () => void): () => void {
    if (typeof window === 'undefined') {
        return () => undefined;
    }
    window.addEventListener(themeEvent, callback);
    return () => window.removeEventListener(themeEvent, callback);
}

export function initializeTheme(): void {
    if (typeof window === 'undefined') {
        return;
    }

    applyTheme();
    if (initialized) {
        return;
    }
    initialized = true;

    const media = window.matchMedia(systemQuery);
    media.addEventListener('change', () => {
        if (getThemePreference() === 'system') {
            applyTheme('system');
        }
    });

    window.addEventListener('storage', (event) => {
        if (event.key !== THEME_STORAGE_KEY) {
            return;
        }
        fallbackPreference = isThemePreference(event.newValue) ? event.newValue : 'system';
        applyTheme(fallbackPreference);
        announceThemeChange();
    });
}
